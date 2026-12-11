// TypeScript mirrors of the Go structs in backend/internal/handlers/handlers.go.
// Keep these in sync when the API contract changes.

export interface Endpoint {
  method: string;
  path: string;
  description: string;
  auth: boolean;
}

export interface DatabaseStatus {
  configured: boolean;
  connected: boolean;
  name: string;
  latencyMs?: number;
  error?: string;
}

export interface ApiSummary {
  message: string;
  app: string;
  version: string;
  environment: string;
  goVersion: string;
  serverTime: string;
  uptimeSeconds: number;
  database: DatabaseStatus;
  wsClients: number;
  endpoints: Endpoint[];
}

export interface HelloResponse {
  message: string;
}
