import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressBarModule } from '@angular/material/progress-bar';

import { AuthService } from '../../core/services/auth.service';
import { apiError } from './login.component';

@Component({
  selector: 'app-register',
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
            <mat-card-title>Create account</mat-card-title>
            <mat-card-subtitle>Takes 10 seconds</mat-card-subtitle>
          </mat-card-header>
          <mat-card-content>
            <form [formGroup]="form" (ngSubmit)="submit()" class="d-flex flex-column">
              <mat-form-field appearance="outline">
                <mat-label>Username</mat-label>
                <input matInput formControlName="username" autocomplete="username" />
                <mat-hint>3-32 letters, digits, _ . -</mat-hint>
              </mat-form-field>
              <mat-form-field appearance="outline" class="mt-2">
                <mat-label>Email</mat-label>
                <input matInput type="email" formControlName="email" autocomplete="email" />
              </mat-form-field>
              <mat-form-field appearance="outline">
                <mat-label>Password</mat-label>
                <input matInput type="password" formControlName="password" autocomplete="new-password" />
                <mat-hint>At least 8 characters</mat-hint>
              </mat-form-field>
              @if (error()) { <div class="text-danger small my-2">{{ error() }}</div> }
              <button mat-flat-button color="primary" type="submit" class="mt-3" [disabled]="form.invalid || loading()">
                Register
              </button>
            </form>
          </mat-card-content>
          <mat-card-actions class="px-3 pb-3 small">
            Have an account?&nbsp;<a routerLink="/login">Login</a>
          </mat-card-actions>
        </mat-card>
      </div>
    </div>
  `,
})
export class RegisterComponent {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);

  readonly loading = signal(false);
  readonly error = signal<string | null>(null);

  // Mirrors the backend validation (handlers/auth.go) for instant feedback;
  // the server remains the source of truth.
  readonly form = inject(FormBuilder).nonNullable.group({
    username: ['', [Validators.required, Validators.pattern(/^[a-zA-Z0-9_.-]{3,32}$/)]],
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required, Validators.minLength(8), Validators.maxLength(72)]],
  });

  submit(): void {
    if (this.form.invalid) return;
    const { username, email, password } = this.form.getRawValue();
    this.loading.set(true);
    this.error.set(null);
    this.auth.register(username, email, password).subscribe({
      next: () => void this.router.navigateByUrl('/map'),
      error: (e) => {
        this.loading.set(false);
        this.error.set(apiError(e, 'Registration failed'));
      },
    });
  }
}
