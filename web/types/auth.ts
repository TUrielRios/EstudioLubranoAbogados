export type Role = "admin" | "supervisor" | "operador";

export interface AuthenticatedUser {
  id: string;
  nombre: string;
  email: string;
  role: Role;
}

export interface LoginResponse {
  access_token: string;
  expires_at: string;
  user: AuthenticatedUser;
}
