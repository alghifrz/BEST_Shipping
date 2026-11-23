import { apiFetch } from "./client";

export type Principal = {
  id: string;
  username: string;
  display_name: string;
  role: "admin" | "kkm" | string;
  vessel_ids: string[];
};

export function login(username: string, password: string): Promise<Principal> {
  return apiFetch<Principal>("/api/auth/login", {
    method: "POST",
    body: JSON.stringify({ username, password }),
  });
}

export function logout(): Promise<void> {
  return apiFetch<void>("/api/auth/logout", { method: "POST" });
}

export function fetchMe(): Promise<Principal> {
  return apiFetch<Principal>("/api/auth/me");
}
