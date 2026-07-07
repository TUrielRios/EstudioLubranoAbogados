import { apiFetch } from "@/lib/api-client";
import type { LoginResponse } from "@/types/auth";

export function login(email: string, password: string) {
  return apiFetch<LoginResponse>("/auth/login", {
    body: { email, password },
    skipAuth: true,
  });
}

export function logout() {
  return apiFetch<{ message: string }>("/auth/logout", { method: "POST" });
}

export function forgotPassword(email: string) {
  return apiFetch<{ message: string }>("/auth/forgot-password", {
    body: { email },
    skipAuth: true,
  });
}

export function resetPassword(token: string, newPassword: string) {
  return apiFetch<{ message: string }>("/auth/reset-password", {
    body: { token, new_password: newPassword },
    skipAuth: true,
  });
}
