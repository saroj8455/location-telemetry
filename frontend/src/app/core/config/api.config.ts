import { environment } from '../../../environments/environment';

/** Base URL for REST calls, e.g. '/api' (web) or 'http://127.0.0.1:4200/api' (mobile). */
export const API_BASE = environment.apiBaseUrl;

/** WebSocket URL. Derived from the page origin when not configured (works behind nginx). */
export function wsUrl(): string {
  if (environment.wsUrl) {
    return environment.wsUrl;
  }
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
  return `${proto}://${window.location.host}/ws`;
}
