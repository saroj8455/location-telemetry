// Mirrors backend models.User and handlers.AuthResponse.
export interface User {
  id: string;
  username: string;
  email: string;
  createdAt: string;
}

export interface AuthResponse {
  token: string;
  expiresAt: string;
  user: User;
}

export interface Session extends AuthResponse {}
