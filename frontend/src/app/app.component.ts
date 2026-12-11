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

interface NavItem {
  path: string;
  icon: string;
  label: string;
  exact?: boolean;
}

/**
 * Root shell.
 *  - Top bar (all sizes): logo + brand, desktop nav links (≥ md), realtime dot, user menu.
 *  - Bottom navigation (< md, logged in): app-style tabs for phones.
 * Injecting SocketService here instantiates it, so its effect connects the
 * WebSocket as soon as a user is logged in, whatever page they are on.
 */
@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet, RouterLink, RouterLinkActive, MatToolbarModule, MatIconModule, MatButtonModule, MatMenuModule, MatTooltipModule],
  templateUrl: './app.component.html',
  styleUrl: './app.component.scss',
})
export class AppComponent {
  readonly auth = inject(AuthService);
  readonly socket = inject(SocketService);
  readonly location = inject(LocationService);

  readonly nav: NavItem[] = [
    { path: '/', icon: 'home', label: 'Home', exact: true },
    { path: '/map', icon: 'map', label: 'Map' },
    { path: '/chat', icon: 'forum', label: 'Chat' },
    { path: '/status', icon: 'monitor_heart', label: 'Status' },
  ];

  async logout(): Promise<void> {
    await this.location.stop();
    this.auth.logout();
  }
}
