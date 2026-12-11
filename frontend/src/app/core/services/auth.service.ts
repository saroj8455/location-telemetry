import { Injectable, computed, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Router } from '@angular/router';
import { Observable, map, tap } from 'rxjs';

import { API_BASE } from '../config/api.config';
import { AuthResponse, Session, User } from '../models/auth.model';

const STORAGE_KEY = 'lt.session';

/**
 * Owns the login session (JWT + user). State lives in a signal so the toolbar,
 * guards and SocketService all react to login/logout automatically.
 *
 * Storage: localStorage (works in browsers and the Capacitor WebView).
 * Trade-off: readable by injected JS (XSS). An httpOnly cookie avoids that
 * but needs CSRF protection and doesn't suit native apps. See docs/12-auth-jwt.md.
 */
@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);

  private readonly session = signal<Session | null>(this.restore());

  readonly user = computed<User | null>(() => this.session()?.user ?? null);
  readonly token = computed<string | null>(() => this.session()?.token ?? null);
  readonly isLoggedIn = computed(() => this.token() !== null);

  login(email: string, password: string): Observable<User> {
    return this.http
      .post<AuthResponse>(`${API_BASE}/auth/login`, { email, password })
      .pipe(tap((res) => this.store(res)), map((res) => res.user));
  }

  register(username: string, email: string, password: string): Observable<User> {
    return this.http
      .post<AuthResponse>(`${API_BASE}/auth/register`, { username, email, password })
      .pipe(tap((res) => this.store(res)), map((res) => res.user));
  }

  logout(redirect = true): void {
    localStorage.removeItem(STORAGE_KEY);
    this.session.set(null);
    if (redirect) {
      void this.router.navigate(['/login']);
    }
  }

  private store(res: AuthResponse): void {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(res));
    this.session.set(res);
  }

  /** Restores a non-expired session after reload / app restart. */
  private restore(): Session | null {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (!raw) return null;
      const s = JSON.parse(raw) as Session;
      if (!s.token || new Date(s.expiresAt).getTime() <= Date.now()) {
        localStorage.removeItem(STORAGE_KEY);
        return null;
      }
      return s;
    } catch {
      return null;
    }
  }
}
