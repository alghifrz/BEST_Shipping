import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchMyPMSChecklists,
  fetchNotifications,
  markNotificationRead,
  PMS_STATUS_LABELS,
  pmsStatusBadge,
} from "../api/pms";
import { AppChrome } from "../components/AppChrome";

export function PMSMinePage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const notifs = useQuery({
    queryKey: ["notifications"],
    queryFn: fetchNotifications,
    enabled: me.data?.role === "kkm",
  });
  const mine = useQuery({
    queryKey: ["pms", "mine"],
    queryFn: fetchMyPMSChecklists,
    enabled: me.data?.role === "kkm",
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "admin") navigate("/admin/pms", { replace: true });
  }, [me.data, navigate]);

  const markRead = useMutation({
    mutationFn: markNotificationRead,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["notifications"] }),
  });

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  if (!me.data) {
    return (
      <main className="container page">
        <div className="island">
          <p className="t-body t-secondary">Memuat…</p>
        </div>
      </main>
    );
  }

  return (
    <AppChrome me={me.data} onLogout={onLogout}>
      <header className="stack stack--sm">
        <p className="t-caption t-muted">Perawatan bulanan</p>
        <h1 className="t-title-1">Checklist PMS</h1>
        <p className="t-subhead t-secondary">Notifikasi dan daftar checklist kapal Anda.</p>
      </header>

      <section className="stack stack--sm">
        <p className="list-header">Notifikasi</p>
        {notifs.data && notifs.data.items.length === 0 ? (
          <div className="island">
            <p className="t-body t-secondary">Belum ada notifikasi.</p>
          </div>
        ) : null}
        {notifs.data?.items.map((n) => (
          <div key={n.id} className={`banner${n.is_read ? "" : " island--elevated"}`}>
            <span className="banner__dot" aria-hidden="true" />
            <div className="stack stack--sm" style={{ flex: 1 }}>
              <p className="banner__title">{n.title}</p>
              <p className="banner__body">{n.body}</p>
              <div className="row row--wrap">
                {n.kind === "daily_missing" ? (
                  <Link
                    to="/laporan"
                    className="btn btn--tinted"
                    onClick={() => {
                      if (!n.is_read) markRead.mutate(n.id);
                    }}
                  >
                    Isi laporan harian
                  </Link>
                ) : n.ref_id ? (
                  <Link
                    to={`/pms/${n.ref_id}`}
                    className="btn btn--tinted"
                    onClick={() => {
                      if (!n.is_read) markRead.mutate(n.id);
                    }}
                  >
                    Buka checklist
                  </Link>
                ) : null}
                {!n.is_read ? (
                  <button type="button" className="btn btn--plain" onClick={() => markRead.mutate(n.id)}>
                    Tandai dibaca
                  </button>
                ) : null}
              </div>
            </div>
          </div>
        ))}
      </section>

      <section className="stack stack--sm">
        <p className="list-header">Riwayat checklist</p>
        {mine.data && mine.data.items.length === 0 ? (
          <div className="island empty">
            <p className="empty__title">Belum ada checklist</p>
            <p className="t-body t-secondary">Checklist muncul setiap tanggal 1 (atau setelah seed/generate).</p>
          </div>
        ) : null}
        {mine.data && mine.data.items.length > 0 ? (
          <div className="list">
            {mine.data.items.map((c) => (
              <Link key={c.id} to={`/pms/${c.id}`} className="list__row">
                <div className="stack stack--sm" style={{ flex: 1, minWidth: 0 }}>
                  <span className="list__title">
                    {c.period} · {c.department === "engine" ? "Engine" : c.department === "deck" ? "Deck" : c.department}
                  </span>
                  <span className="list__detail">{c.vessel_name}</span>
                </div>
                <span className={pmsStatusBadge(c.status)}>
                  {PMS_STATUS_LABELS[c.status] ?? c.status}
                </span>
              </Link>
            ))}
          </div>
        ) : null}
      </section>
    </AppChrome>
  );
}
