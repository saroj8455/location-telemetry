import { Injectable, NgZone, inject, signal } from '@angular/core';
import { Capacitor, CapacitorHttp, registerPlugin } from '@capacitor/core';
import { App } from '@capacitor/app';
import { Geolocation, Position } from '@capacitor/geolocation';
import { LocalNotifications } from '@capacitor/local-notifications';
import type { BackgroundGeolocationPlugin, Location as BgLocation } from '@capacitor-community/background-geolocation';
import { firstValueFrom } from 'rxjs';

import { API_BASE } from '../config/api.config';
import { LocationInput } from '../models/realtime.model';
import { ApiService } from './api.service';
import { AuthService } from './auth.service';
import { SocketService } from './socket.service';

const BackgroundGeolocation = registerPlugin<BackgroundGeolocationPlugin>('BackgroundGeolocation');
const DEVICE_KEY = 'lt.deviceId';
const MIN_INTERVAL_MS = 3000; // throttle: at most one send every 3 s …
const MIN_DISTANCE_M = 5; // … unless we moved at least 5 m

export interface Fix {
  latitude: number;
  longitude: number;
  accuracy: number;
  speed?: number;
  heading?: number;
  time: number;
}

/**
 * Streams this device's GPS position to the backend.
 *
 * Position source:
 *   - Native (Android): @capacitor-community/background-geolocation. Runs a
 *     foreground service (persistent notification) so fixes keep arriving
 *     when the app is backgrounded or the screen is off.
 *   - Web: @capacitor/geolocation (wraps navigator.geolocation; needs HTTPS or localhost).
 *
 * Transport for each fix:
 *   - App in foreground AND socket connected → WebSocket LOCATION_UPDATE.
 *   - Otherwise → HTTP POST /api/location/ping. On native we use CapacitorHttp
 *     (native networking) because Android throttles WebView requests after
 *     ~5 min in the background.
 */
@Injectable({ providedIn: 'root' })
export class LocationService {
  private readonly socket = inject(SocketService);
  private readonly api = inject(ApiService);
  private readonly auth = inject(AuthService);
  private readonly zone = inject(NgZone);

  readonly sharing = signal(false);
  readonly lastFix = signal<Fix | null>(null);
  readonly lastTransport = signal<'ws' | 'http' | null>(null);
  readonly sentCount = signal(0);
  readonly error = signal<string | null>(null);
  readonly isNative = Capacitor.isNativePlatform();
  readonly deviceId = this.loadDeviceId();

  private watcherId: string | null = null;
  private appActive = true;
  private lastSent: Fix | null = null;

  constructor() {
    if (this.isNative) {
      void App.addListener('appStateChange', ({ isActive }) =>
        this.zone.run(() => {
          this.appActive = isActive;
          if (isActive) this.socket.reconnect();
        }),
      );
    } else {
      document.addEventListener('visibilitychange', () => {
        this.appActive = document.visibilityState === 'visible';
      });
    }
  }

  async start(): Promise<void> {
    if (this.sharing()) return;
    this.error.set(null);
    try {
      if (this.isNative) {
        await this.requestNotificationPermission();
        this.watcherId = await BackgroundGeolocation.addWatcher(
          {
            backgroundTitle: 'Location Telemetry',
            backgroundMessage: 'Sharing your live location. Tap to open.',
            requestPermissions: true,
            stale: false,
            distanceFilter: MIN_DISTANCE_M,
          },
          (loc?: BgLocation, err?: { code?: string; message: string }) =>
            this.zone.run(() => {
              if (err) return this.fail(err.code === 'NOT_AUTHORIZED' ? 'Location permission denied' : err.message);
              if (loc)
                this.onFix({
                  latitude: loc.latitude,
                  longitude: loc.longitude,
                  accuracy: loc.accuracy,
                  speed: loc.speed ?? undefined,
                  heading: loc.bearing ?? undefined,
                  time: loc.time ?? Date.now(),
                });
            }),
        );
      } else {
        this.watcherId = await Geolocation.watchPosition(
          { enableHighAccuracy: true, timeout: 20_000, maximumAge: 5_000 },
          (pos: Position | null, err?: { message?: string }) =>
            this.zone.run(() => {
              if (err) return this.fail(err.message ?? 'Location unavailable');
              if (pos) this.onFix(this.fromPosition(pos));
            }),
        );
      }
      this.sharing.set(true);
    } catch (e) {
      this.fail(e instanceof Error ? e.message : String(e));
    }
  }

  async stop(): Promise<void> {
    if (this.watcherId) {
      if (this.isNative) {
        await BackgroundGeolocation.removeWatcher({ id: this.watcherId });
      } else {
        await Geolocation.clearWatch({ id: this.watcherId });
      }
    }
    this.watcherId = null;
    this.sharing.set(false);
  }

  /** One-off position (used to centre the map). */
  async currentPosition(): Promise<Fix | null> {
    try {
      return this.fromPosition(await Geolocation.getCurrentPosition({ enableHighAccuracy: true, timeout: 10_000 }));
    } catch {
      return null;
    }
  }

  private onFix(fix: Fix): void {
    this.lastFix.set(fix);
    if (!this.shouldSend(fix)) return;
    this.lastSent = fix;

    const input: LocationInput = {
      deviceId: this.deviceId,
      latitude: fix.latitude,
      longitude: fix.longitude,
      accuracy: fix.accuracy,
      speed: fix.speed,
      heading: fix.heading,
      timestamp: new Date(fix.time).toISOString(),
    };

    if (this.appActive && this.socket.isConnected()) {
      this.socket.send({ type: 'LOCATION_UPDATE', payload: input });
      this.markSent('ws');
    } else {
      void this.ping(input);
    }
  }

  private async ping(input: LocationInput): Promise<void> {
    try {
      if (this.isNative) {
        const res = await CapacitorHttp.post({
          url: `${API_BASE}/location/ping`,
          headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${this.auth.token()}` },
          data: input,
        });
        if (res.status >= 300) throw new Error(`ping failed: HTTP ${res.status}`);
      } else {
        await firstValueFrom(this.api.pingLocation(input));
      }
      this.zone.run(() => this.markSent('http'));
    } catch (e) {
      this.zone.run(() => this.error.set(e instanceof Error ? e.message : 'ping failed'));
    }
  }

  private markSent(via: 'ws' | 'http'): void {
    this.lastTransport.set(via);
    this.sentCount.update((n) => n + 1);
    this.error.set(null);
  }

  private shouldSend(fix: Fix): boolean {
    const prev = this.lastSent;
    if (!prev) return true;
    return fix.time - prev.time >= MIN_INTERVAL_MS || distanceMeters(prev, fix) >= MIN_DISTANCE_M;
  }

  private fail(msg: string): void {
    this.error.set(msg);
  }

  private async requestNotificationPermission(): Promise<void> {
    // Android 13+: the foreground-service notification needs POST_NOTIFICATIONS.
    try {
      const p = await LocalNotifications.checkPermissions();
      if (p.display !== 'granted') await LocalNotifications.requestPermissions();
    } catch {
      /* non-fatal: tracking still works, the notification is just hidden */
    }
  }

  private fromPosition(p: Position): Fix {
    return {
      latitude: p.coords.latitude,
      longitude: p.coords.longitude,
      accuracy: p.coords.accuracy,
      speed: p.coords.speed ?? undefined,
      heading: p.coords.heading ?? undefined,
      time: p.timestamp,
    };
  }

  private loadDeviceId(): string {
    let id = localStorage.getItem(DEVICE_KEY);
    if (!id) {
      const rand = globalThis.crypto?.randomUUID?.() ?? `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
      id = `${Capacitor.getPlatform()}-${rand.slice(0, 8)}`;
      localStorage.setItem(DEVICE_KEY, id);
    }
    return id;
  }
}

/** Haversine distance in metres. */
export function distanceMeters(a: { latitude: number; longitude: number }, b: { latitude: number; longitude: number }): number {
  const R = 6_371_000;
  const toRad = (d: number) => (d * Math.PI) / 180;
  const dLat = toRad(b.latitude - a.latitude);
  const dLng = toRad(b.longitude - a.longitude);
  const h = Math.sin(dLat / 2) ** 2 + Math.cos(toRad(a.latitude)) * Math.cos(toRad(b.latitude)) * Math.sin(dLng / 2) ** 2;
  return 2 * R * Math.asin(Math.sqrt(h));
}
