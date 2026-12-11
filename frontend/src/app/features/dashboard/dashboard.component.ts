import { Component, OnInit, inject, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatChipsModule } from '@angular/material/chips';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatTableModule } from '@angular/material/table';
import { finalize } from 'rxjs';

import { ApiService } from '../../core/services/api.service';
import { ApiSummary } from '../../core/models/api-summary.model';

// Dashboard: calls GET /api/summary and renders the result.
// State is held in Angular signals (17's recommended reactive primitive).
@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [
    DatePipe,
    MatCardModule,
    MatButtonModule,
    MatIconModule,
    MatChipsModule,
    MatProgressSpinnerModule,
    MatTableModule,
  ],
  templateUrl: './dashboard.component.html',
  styleUrl: './dashboard.component.scss',
})
export class DashboardComponent implements OnInit {
  private readonly api = inject(ApiService);

  readonly summary = signal<ApiSummary | null>(null);
  readonly loading = signal(false);
  readonly error = signal<string | null>(null);
  readonly columns = ['method', 'path', 'auth', 'description'];

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);
    this.api
      .getSummary()
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (data) => this.summary.set(data),
        error: () => this.error.set('Could not reach the backend. Is the API container running?'),
      });
  }
}
