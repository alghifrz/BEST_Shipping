import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";

/** Halaman admin: arahkan ke /masuk bila belum login, ke /pms bila KKM. Dipakai bersama oleh semua halaman admin. */
export function useRequireAdmin() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    } else if (me.data?.role === "kkm") {
      navigate("/pms", { replace: true });
    }
  }, [me.error, me.data, navigate]);

  const onLogout = useCallback(async () => {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }, [navigate, queryClient]);

  return { me: me.data, isAdmin: me.data?.role === "admin", onLogout };
}
