import { Routes } from '@angular/router';

import { authGuard, guestGuard } from './core/guards/auth.guards';

// Every page is lazy-loaded with loadComponent (separate JS chunk). Leaflet is
// only downloaded when the user opens /map.
export const routes: Routes = [
  {
    path: '',
    loadComponent: () => import('./features/home/home.component').then((m) => m.HomeComponent),
    title: 'Location Telemetry: live location & team chat',
  },
  {
    path: 'status',
    loadComponent: () => import('./features/status/status.component').then((m) => m.StatusComponent),
    title: 'System status · Location Telemetry',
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
