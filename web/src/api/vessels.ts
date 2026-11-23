import { apiFetch } from "./client";

export type Vessel = {
  id: string;
  name: string;
};

export function fetchVessels(): Promise<{ items: Vessel[] }> {
  return apiFetch("/api/vessels");
}
