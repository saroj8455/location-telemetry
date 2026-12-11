import { AfterViewInit, Component, DestroyRef, ElementRef, NgZone, computed, inject, signal, viewChild } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { DatePipe, DecimalPipe } from '@angular/common';
import { MatCardModule } from '@angular/material/card';
import { MatSlideToggleModule } from '@angular/material/slide-toggle';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatListModule } from '@angular/material/list';
import { MatTooltipModule } from '@angular/material/tooltip';
import * as L from 'leaflet';

import { ApiService } from '../../core/services/api.service';
import { AuthService } from '../../core/services/auth.service';
import { LocationService } from '../../core/services/location.service';
import { SocketService } from '../../core/services/socket.service';
import { DeviceLocation } from '../../core/models/realtime.model';

const DEFAULT_CENTER: L.LatLngTuple = [20.5937, 78.9629]; // India
const ONLINE_MS = 2 * 60_000; // a device is "live" if it reported in the last 2 minutes

/**
 * Live map:
 *  - initial positions from GET /api/locations/latest
 *  - WATCH_LOCATIONS over the socket → LOCATION_UPDATE events move markers
 *  - "Share my location" toggle drives LocationService
 *
 * Leaflet is plain DOM/JS, not Angular. We create the map OUTSIDE Angular's zone
 * so its many mouse/animation events don't trigger change detection.
 */
@Component({
  selector: 'app-tracker',
  standalone: true,
  imports: [DatePipe, DecimalPipe, MatCardModule, MatSlideToggleModule, MatButtonModule, MatIconModule, MatListModule, MatTooltipModule],
  templateUrl: './tracker.component.html',
  styleUrl: './tracker.component.scss',
})
export class TrackerComponent implements AfterViewInit {
  private readonly api = inject(ApiService);
  private readonly socket = inject(SocketService);
  private readonly zone = inject(NgZone);
  private readonly destroyRef = inject(DestroyRef);
  readonly auth = inject(AuthService);
  readonly location = inject(LocationService);

  private readonly mapEl = viewChild.required<ElementRef<HTMLDivElement>>('map');
  private map?: L.Map;
  private readonly markers = new Map<string, L.Marker>();
  private accuracyCircle?: L.Circle;
  private centeredOnSelf = false;

  readonly devices = signal<Map<string, DeviceLocation>>(new Map());
  readonly deviceList = computed(() =>
    [...this.devices().values()].sort((a, b) => Date.parse(b.timestamp) - Date.parse(a.timestamp)),
  );
  readonly now = signal(Date.now());

  ngAfterViewInit(): void {
    this.zone.runOutsideAngular(() => this.initMap());

    this.api.getLatestLocations().subscribe((list) => list.forEach((l) => this.upsert(l)));
    this.socket.watchLocations(true);
    this.socket
      .on('LOCATION_UPDATE')
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((p) => this.upsert(p as DeviceLocation));

    const tick = setInterval(() => this.now.set(Date.now()), 15_000);
    this.destroyRef.onDestroy(() => {
      clearInterval(tick);
      this.socket.watchLocations(false);
      this.map?.remove();
    });

    // Centre on our own position once (doesn't start sharing).
    void this.location.currentPosition().then((fix) => {
      if (fix && !this.centeredOnSelf) {
        this.centeredOnSelf = true;
        this.zone.runOutsideAngular(() => this.map?.setView([fix.latitude, fix.longitude], 15));
      }
    });
  }

  async toggleSharing(on: boolean): Promise<void> {
    if (on) {
      await this.location.start();
    } else {
      await this.location.stop();
    }
  }

  isOnline(d: DeviceLocation): boolean {
    return this.now() - new Date(d.timestamp).getTime() < ONLINE_MS;
  }

  isMine(d: DeviceLocation): boolean {
    return d.deviceId === this.location.deviceId;
  }

  focus(d: DeviceLocation): void {
    this.zone.runOutsideAngular(() => {
      this.map?.setView([d.latitude, d.longitude], 17);
      this.markers.get(d.deviceId)?.openPopup();
    });
  }

  fitAll(): void {
    const pts = this.deviceList().map((d) => L.latLng(d.latitude, d.longitude));
    if (pts.length) this.zone.runOutsideAngular(() => this.map?.fitBounds(L.latLngBounds(pts).pad(0.2), { maxZoom: 16 }));
  }

  private initMap(): void {
    this.map = L.map(this.mapEl().nativeElement, { zoomControl: true }).setView(DEFAULT_CENTER, 5);
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      maxZoom: 19,
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
    }).addTo(this.map);
    // The container may still be resizing when the route animates in.
    setTimeout(() => this.map?.invalidateSize(), 200);
  }

  private upsert(loc: DeviceLocation): void {
    const prev = this.devices().get(loc.deviceId);
    // Ignore out-of-order fixes (late background pings). Compare as numbers: RFC 3339 strings
    // with different fractional-second lengths don't sort correctly as text.
    if (prev && Date.parse(prev.timestamp) > Date.parse(loc.timestamp)) return;

    this.devices.update((m) => new Map(m).set(loc.deviceId, loc));

    this.zone.runOutsideAngular(() => {
      if (!this.map) return;
      const latlng = L.latLng(loc.latitude, loc.longitude);
      const mine = this.isMine(loc);
      const icon = L.divIcon({
        className: '',
        html: `<div class="lt-marker ${mine ? 'mine' : ''}"><span>${escapeHtml(loc.username)}</span></div>`,
        iconSize: [18, 18],
        iconAnchor: [9, 9],
        popupAnchor: [0, -10],
      });
      const popup = `<b>${escapeHtml(loc.username)}</b><br>${loc.deviceId}<br>±${Math.round(loc.accuracy)} m · via ${loc.source}<br>${new Date(loc.timestamp).toLocaleTimeString()}`;

      let marker = this.markers.get(loc.deviceId);
      if (marker) {
        marker.setLatLng(latlng).setIcon(icon).setPopupContent(popup);
      } else {
        marker = L.marker(latlng, { icon }).bindPopup(popup).addTo(this.map);
        this.markers.set(loc.deviceId, marker);
      }

      if (mine) {
        this.accuracyCircle ??= L.circle(latlng, { radius: loc.accuracy, color: '#3f51b5', weight: 1, fillOpacity: 0.1 }).addTo(this.map);
        this.accuracyCircle.setLatLng(latlng).setRadius(loc.accuracy);
        if (!this.centeredOnSelf) {
          this.centeredOnSelf = true;
          this.map.setView(latlng, 16);
        }
      }
    });
  }
}

function escapeHtml(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!);
}
