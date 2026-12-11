import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { MatToolbarModule } from '@angular/material/toolbar';
import { MatIconModule } from '@angular/material/icon';

// Root shell: Material toolbar + router outlet. Layout spacing uses Bootstrap utilities.
@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet, MatToolbarModule, MatIconModule],
  template: `
    <mat-toolbar color="primary" class="shadow-sm">
      <mat-icon class="me-2">my_location</mat-icon>
      <span>Location Telemetry</span>
    </mat-toolbar>

    <main class="container py-4">
      <router-outlet />
    </main>
  `,
})
export class AppComponent {}
