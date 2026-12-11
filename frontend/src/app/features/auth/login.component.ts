import { Component, inject, input, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressBarModule } from '@angular/material/progress-bar';

import { AuthService } from '../../core/services/auth.service';

/** Error text from the API's {"error": "..."} shape, or a generic fallback. */
export function apiError(err: unknown, fallback: string): string {
  if (err instanceof HttpErrorResponse) {
    if (err.status === 0) return 'Cannot reach the server.';
    return (err.error as { error?: string })?.error ?? fallback;
  }
  return fallback;
}

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink, MatCardModule, MatFormFieldModule, MatInputModule, MatButtonModule, MatIconModule, MatProgressBarModule],
  template: `
    <div class="row justify-content-center">
      <div class="col-12 col-sm-10 col-md-6 col-lg-4">
        <div class="auth-brand">
          <img src="assets/brand/logo.svg" alt="" width="56" height="56" />
          <span class="name">Location Telemetry</span>
        </div>
        <mat-card>
          @if (loading()) { <mat-progress-bar mode="indeterminate" /> }
          <mat-card-header class="mb-3">
            <mat-card-title>Welcome back</mat-card-title>
            <mat-card-subtitle>Log in to chat and share your location</mat-card-subtitle>
          </mat-card-header>
          <mat-card-content>
            <form [formGroup]="form" (ngSubmit)="submit()" class="d-flex flex-column">
              <mat-form-field appearance="outline">
                <mat-label>Email</mat-label>
                <input matInput type="email" formControlName="email" autocomplete="email" />
                <mat-icon matSuffix>mail</mat-icon>
              </mat-form-field>
              <mat-form-field appearance="outline">
                <mat-label>Password</mat-label>
                <input matInput [type]="hide() ? 'password' : 'text'" formControlName="password" autocomplete="current-password" />
                <button mat-icon-button matSuffix type="button" (click)="hide.set(!hide())">
                  <mat-icon>{{ hide() ? 'visibility' : 'visibility_off' }}</mat-icon>
                </button>
              </mat-form-field>
              @if (error()) { <div class="text-danger small mb-3">{{ error() }}</div> }
              <button mat-flat-button color="primary" type="submit" [disabled]="form.invalid || loading()">Login</button>
            </form>
          </mat-card-content>
          <mat-card-actions class="px-3 pb-3 small">
            No account?&nbsp;<a routerLink="/register">Register</a>
          </mat-card-actions>
        </mat-card>
      </div>
    </div>
  `,
})
export class LoginComponent {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);

  /** Bound from ?returnUrl= via withComponentInputBinding(). */
  readonly returnUrl = input<string>('/map');

  readonly loading = signal(false);
  readonly error = signal<string | null>(null);
  readonly hide = signal(true);

  readonly form = inject(FormBuilder).nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', Validators.required],
  });

  submit(): void {
    if (this.form.invalid) return;
    const { email, password } = this.form.getRawValue();
    this.loading.set(true);
    this.error.set(null);
    this.auth.login(email, password).subscribe({
      next: () => void this.router.navigateByUrl(this.returnUrl() || '/map'),
      error: (e) => {
        this.loading.set(false);
        this.error.set(apiError(e, 'Login failed'));
      },
    });
  }
}
