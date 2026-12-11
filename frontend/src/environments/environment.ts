// Production (web) environment. The API is served from the same origin via
// nginx (/api and /ws → backend container), so relative URLs work everywhere.
// wsUrl '' = derive from window.location (ws:// or wss://<host>/ws).
export const environment = {
  production: true,
  apiBaseUrl: '/api',
  wsUrl: '',
};
