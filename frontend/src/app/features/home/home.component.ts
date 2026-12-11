import { Component, OnInit, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatIconModule } from '@angular/material/icon';

import { ApiService } from '../../core/services/api.service';
import { AuthService } from '../../core/services/auth.service';

interface Feature {
  icon: string;
  title: string;
  text: string;
}

/**
 * Landing page (/): brand hero, calls to action (depending on login state),
 * feature overview and a small live system-status pill.
 */
@Component({
  selector: 'app-home',
  standalone: true,
  imports: [RouterLink, MatButtonModule, MatCardModule, MatIconModule],
  templateUrl: './home.component.html',
  styleUrl: './home.component.scss',
})
export class HomeComponent implements OnInit {
  private readonly api = inject(ApiService);
  readonly auth = inject(AuthService);

  /** null = checking, true = all good, false = degraded / unreachable */
  readonly healthy = signal<boolean | null>(null);

  readonly features: Feature[] = [
    { icon: 'map', title: 'Live map', text: 'Every teammate on one map, markers move the moment a new fix arrives.' },
    { icon: 'share_location', title: 'Background tracking', text: 'The Android app keeps sharing with the screen off, using a battery-aware foreground service.' },
    { icon: 'forum', title: 'Instant chat', text: 'Rooms with full history and messages delivered in real time over WebSockets.' },
    { icon: 'verified_user', title: 'Private & secure', text: 'Passwords hashed with bcrypt, every request authorised with a signed JWT.' },
  ];

  readonly steps = [
    { n: 1, title: 'Create an account', text: 'Sign up in seconds on the web or on your phone.' },
    { n: 2, title: 'Share your location', text: 'Flip one switch. Stop any time.' },
    { n: 3, title: 'Stay in sync', text: 'See your team live and chat without refreshing.' },
  ];

  ngOnInit(): void {
    this.api.getSummary().subscribe({
      next: (s) => this.healthy.set(s.database.connected),
      error: () => this.healthy.set(false),
    });
  }
}
