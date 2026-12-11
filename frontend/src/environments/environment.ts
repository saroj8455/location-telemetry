// Production environment. The API is served from the same origin via nginx
// (/api -> backend container), so a relative URL works everywhere.
export const environment = {
  production: true,
  apiBaseUrl: '/api',
};
