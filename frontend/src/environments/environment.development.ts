// Development environment. `npm start` uses proxy.conf.json to forward
// /api and /ws to http://localhost:8080, so relative URLs still work.
export const environment = {
  production: false,
  apiBaseUrl: '/api',
  wsUrl: '',
};
