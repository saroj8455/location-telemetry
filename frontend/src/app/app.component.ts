import { Component, computed, inject } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { filter, map } from 'rxjs';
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

  private readonly router = inject(Router);
  /** Current URL path (no query/fragment), updated after every navigation. */
  private readonly url = toSignal(
    this.router.events.pipe(
      filter((e): e is NavigationEnd => e instanceof NavigationEnd),
      map((e) => e.urlAfterRedirects.split(/[?#]/)[0]),
    ),
    { initialValue: this.router.url.split(/[?#]/)[0] },
  );
  /** Index of the active bottom-nav tab (-1 when on a page that is not a tab). Drives the sliding pill. */
  readonly activeIndex = computed(() => {
    const url = this.url();
    return this.nav.findIndex((n) => (n.exact ? url === n.path : url === n.path || url.startsWith(n.path + '/')));
  });

  async logout(): Promise<void> {
    await this.location.stop();
    this.auth.logout();
  }
}
