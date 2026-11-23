import { apiFetch } from "./client";

export type AdminUser = {
  id: string;
  username: string;
  display_name: string;
  role: "admin" | "kkm" | string;
  is_active: boolean;
  vessel_ids: string[];
};

export type AdminVessel = {
  id: string;
  name: string;
  is_active: boolean;
};

export function fetchAdminUsers(): Promise<{ items: AdminUser[] }> {
  return apiFetch("/api/admin/users/");
}

export function createAdminUser(body: {
  username: string;
  password: string;
  display_name: string;
  role: string;
  is_active?: boolean;
  vessel_ids: string[];
}): Promise<AdminUser> {
  return apiFetch("/api/admin/users/", { method: "POST", body: JSON.stringify(body) });
}

export function updateAdminUser(
  id: string,
  body: {
    display_name: string;
    role: string;
    is_active: boolean;
    vessel_ids: string[];
  },
): Promise<AdminUser> {
  return apiFetch(`/api/admin/users/${encodeURIComponent(id)}`, {
    method: "PUT",
    body: JSON.stringify(body),
  });
}

export function resetAdminUserPassword(id: string, password: string): Promise<void> {
  return apiFetch(`/api/admin/users/${encodeURIComponent(id)}/reset-password`, {
    method: "POST",
    body: JSON.stringify({ password }),
  });
}

export function fetchAdminVessels(): Promise<{ items: AdminVessel[] }> {
  return apiFetch("/api/admin/vessels/");
}

export function createAdminVessel(body: { name: string; is_active: boolean }): Promise<AdminVessel> {
  return apiFetch("/api/admin/vessels/", { method: "POST", body: JSON.stringify(body) });
}

export function updateAdminVessel(
  id: string,
  body: { name: string; is_active: boolean },
): Promise<AdminVessel> {
  return apiFetch(`/api/admin/vessels/${encodeURIComponent(id)}`, {
    method: "PUT",
    body: JSON.stringify(body),
  });
}
