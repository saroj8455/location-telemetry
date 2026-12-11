import { Routes } from '@angular/router';

// Feature pages are lazy-loaded with loadComponent (smaller initial bundle).
export const routes: Routes = [
  {
    path: '',
    loadComponent: () =>
      import('./features/dashboard/dashboard.component').then((m) => m.DashboardComponent),
    title: 'Dashboard · Location Telemetry',
  },
  { path: '**', redirectTo: '' },
];
