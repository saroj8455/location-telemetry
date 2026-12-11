import { Routes } from '@angular/router';

import { authGuard, guestGuard } from './core/guards/auth.guards';

// Every page is lazy-loaded with loadComponent (separate JS chunk). Leaflet is
// only downloaded when the user opens /map.
export const routes: Routes = [
  {
    path: '',
    loadComponent: () => import('./features/dashboard/dashboard.component').then((m) => m.DashboardComponent),
    title: 'Dashboard · Location Telemetry',
  },
  {
    path: 'login',
    canActivate: [guestGuard],
    loadComponent: () => import('./features/auth/login.component').then((m) => m.LoginComponent),
    title: 'Login · Location Telemetry',
  },
  {
    path: 'register',
    canActivate: [guestGuard],
    loadComponent: () => import('./features/auth/register.component').then((m) => m.RegisterComponent),
    title: 'Register · Location Telemetry',
  },
  {
    path: 'chat',
    canActivate: [authGuard],
    loadComponent: () => import('./features/chat/chat.component').then((m) => m.ChatComponent),
    title: 'Chat · Location Telemetry',
  },
  {
    path: 'map',
    canActivate: [authGuard],
    loadComponent: () => import('./features/tracker/tracker.component').then((m) => m.TrackerComponent),
    title: 'Live map · Location Telemetry',
  },
  { path: '**', redirectTo: '' },
];
