import { Component, inject } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { MatToolbarModule } from '@angular/material/toolbar';
import { MatIconModule } from '@angular/material/icon';
import { MatButtonModule } from '@angular/material/button';
import { MatMenuModule } from '@angular/material/menu';
import { MatTooltipModule } from '@angular/material/tooltip';

import { AuthService } from './core/services/auth.service';
import { SocketService } from './core/services/socket.service';
import { LocationService } from './core/services/location.service';

// Root shell: Material toolbar with navigation + router outlet.
// Injecting SocketService here instantiates it, so its effect connects the
// WebSocket as soon as a user is logged in, whatever page they are on.
@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet, RouterLink, RouterLinkActive, MatToolbarModule, MatIconModule, MatButtonModule, MatMenuModule, MatTooltipModule],
  template: `
    <mat-toolbar color="primary" class="shadow-sm app-toolbar">
      <a routerLink="/" class="d-flex align-items-center text-white text-decoration-none me-3">
        <mat-icon class="me-2">my_location</mat-icon>
        <span class="d-none d-sm-inline">Location Telemetry</span>
      </a>

      @if (auth.isLoggedIn()) {
        <a mat-button routerLink="/map" routerLinkActive="active-link">
          <mat-icon>map</mat-icon><span class="d-none d-md-inline ms-1">Map</span>
        </a>
        <a mat-button routerLink="/chat" routerLinkActive="active-link">
          <mat-icon>chat</mat-icon><span class="d-none d-md-inline ms-1">Chat</span>
        </a>
      }
      <a mat-button routerLink="/" routerLinkActive="active-link" [routerLinkActiveOptions]="{ exact: true }">
        <mat-icon>dashboard</mat-icon><span class="d-none d-md-inline ms-1">API</span>
      </a>

      <span class="flex-grow-1"></span>

      @if (auth.user(); as user) {
        @if (location.sharing()) {
          <mat-icon class="me-2 sharing-icon" matTooltip="Sharing your location">share_location</mat-icon>
        }
        <span class="status-dot me-2" [class]="socket.status()" [matTooltip]="'Realtime: ' + socket.status()"></span>
        <button mat-button [matMenuTriggerFor]="userMenu">
          <mat-icon>account_circle</mat-icon>
          <span class="d-none d-sm-inline ms-1">{{ user.username }}</span>
        </button>
        <mat-menu #userMenu="matMenu">
          <div class="px-3 py-2 small text-muted">{{ user.email }}</div>
          <button mat-menu-item (click)="logout()"><mat-icon>logout</mat-icon>Logout</button>
        </mat-menu>
      } @else {
        <a mat-button routerLink="/login">Login</a>
        <a mat-stroked-button routerLink="/register" class="ms-1 text-white">Register</a>
      }
    </mat-toolbar>

    <main class="container py-3 py-md-4">
      <router-outlet />
    </main>
  `,
  styles: `
    .app-toolbar { position: sticky; top: 0; z-index: 1000; padding-top: env(safe-area-inset-top); height: auto; min-height: 64px; }
    .active-link { background: rgba(255, 255, 255, 0.15); }
    .status-dot { width: 10px; height: 10px; border-radius: 50%; display: inline-block; background: #9e9e9e; }
    .status-dot.connected { background: #4caf50; }
    .status-dot.connecting { background: #ffb300; }
    .sharing-icon { color: #b9f6ca; }
  `,
})
export class AppComponent {
  readonly auth = inject(AuthService);
  readonly socket = inject(SocketService);
  readonly location = inject(LocationService);

  async logout(): Promise<void> {
    await this.location.stop();
    this.auth.logout();
  }
}
