import { API_URL } from "@/lib/env";
import { ApiError, type ApiErrorBody } from "@/types/api";

// Access token lives in memory only (never localStorage) to limit XSS
// exposure. The refresh token is an httpOnly cookie the browser sends
// automatically — this module never touches it directly.
let accessToken: string | null = null;
let onUnauthorized: (() => void) | null = null;

export function setAccessToken(token: string | null) {
  accessToken = token;
}

export function getAccessToken() {
  return accessToken;
}

// AuthProvider registers this once on mount so apiFetch can clear client
// state (and redirect to /login) when a refresh attempt fails.
export function registerUnauthorizedHandler(handler: () => void) {
  onUnauthorized = handler;
}

interface RequestOptions extends Omit<RequestInit, "body"> {
  body?: unknown;
  skipAuth?: boolean;
}

let refreshPromise: Promise<boolean> | null = null;

async function refreshAccessToken(): Promise<boolean> {
  // Coalesce concurrent 401s into a single refresh call.
  if (!refreshPromise) {
    refreshPromise = fetch(`${API_URL}/auth/refresh`, {
      method: "POST",
      credentials: "include",
    })
      .then(async (res) => {
        if (!res.ok) return false;
        const data = await res.json();
        setAccessToken(data.data.access_token);
        return true;
      })
      .catch(() => false)
      .finally(() => {
        refreshPromise = null;
      });
  }
  return refreshPromise;
}

export async function apiFetch<T>(
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  const { body, skipAuth, headers, ...rest } = options;

  // FormData sets its own multipart boundary in the Content-Type header —
  // never JSON.stringify it or override that header.
  const isFormData = body instanceof FormData;

  const doFetch = () =>
    fetch(`${API_URL}${path}`, {
      ...rest,
      method: rest.method ?? (body ? "POST" : "GET"),
      credentials: "include",
      headers: {
        ...(body !== undefined && !isFormData
          ? { "Content-Type": "application/json" }
          : {}),
        ...(!skipAuth && accessToken
          ? { Authorization: `Bearer ${accessToken}` }
          : {}),
        ...headers,
      },
      body: isFormData
        ? (body as FormData)
        : body !== undefined
          ? JSON.stringify(body)
          : undefined,
    });

  let response = await doFetch();

  if (response.status === 401 && !skipAuth) {
    const refreshed = await refreshAccessToken();
    if (refreshed) {
      response = await doFetch();
    } else {
      onUnauthorized?.();
      throw new ApiError(401, "unauthorized", "Sesión expirada");
    }
  }

  if (!response.ok) {
    const body: ApiErrorBody | null = await response.json().catch(() => null);
    throw new ApiError(
      response.status,
      body?.error.code ?? "unknown_error",
      body?.error.message ?? "Ocurrió un error inesperado",
    );
  }

  if (response.status === 204) return undefined as T;

  const json = await response.json();
  return json.data as T;
}
