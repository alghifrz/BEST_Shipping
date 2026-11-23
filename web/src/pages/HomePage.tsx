import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { fetchMyReports, todayWIB } from "../api/dailyReport";
import {
  currentPeriodWIB,
  fetchMyPMSChecklists,
  fetchNotifications,
  fetchUnreadCount,
  pmsDeptLabel,
  PMS_STATUS_LABELS,
  pmsStatusBadge,
} from "../api/pms";
import { fetchVessels } from "../api/vessels";
import { AppChrome } from "../components/AppChrome";
import { VesselPicker } from "../components/VesselPicker";
import { pickDefaultVesselId, setPreferredVesselId } from "../lib/prefs";

function greeting(): string {
  const hour = Number(
    new Intl.DateTimeFormat("en-GB", {
      timeZone: "Asia/Jakarta",
      hour: "2-digit",
      hour12: false,
    }).format(new Date()),
  );
  if (hour < 11) return "Selamat pagi";
  if (hour < 15) return "Selamat siang";
  if (hour < 18) return "Selamat sore";
  return "Selamat malam";
}

function todayLabel(): string {
  return new Intl.DateTimeFormat("id-ID", {
    timeZone: "Asia/Jakarta",
    weekday: "long",
    day: "numeric",
    month: "long",
  }).format(new Date());
}

export function HomePage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const today = todayWIB();
  const period = currentPeriodWIB();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: fetchMe,
    retry: false,
  });
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: me.data?.role === "kkm",
  });
  const reports = useQuery({
    queryKey: ["daily-reports", "mine"],
    queryFn: () => fetchMyReports(40),
    enabled: me.data?.role === "kkm",
  });
  const pms = useQuery({
    queryKey: ["pms", "mine"],
    queryFn: fetchMyPMSChecklists,
    enabled: me.data?.role === "kkm",
  });
  const unread = useQuery({
    queryKey: ["notifications", "unread-count"],
    queryFn: fetchUnreadCount,
    enabled: me.data?.role === "kkm",
  });
  const notifs = useQuery({
    queryKey: ["notifications"],
    queryFn: fetchNotifications,
    enabled: me.data?.role === "kkm",
  });

  const [vesselId, setVesselId] = useState("");

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "admin") {
      navigate("/admin", { replace: true });
    }
  }, [me.data, navigate]);

  useEffect(() => {
    const list = vessels.data?.items ?? [];
    if (!list.length) return;
    const next = pickDefaultVesselId(list.map((v) => v.id));
    if (!vesselId || !list.some((v) => v.id === vesselId)) {
      setVesselId(next);
    }
  }, [vessels.data, vesselId]);

  const firstName = useMemo(() => {
    if (!me.data) return "";
    return me.data.display_name.split(" ")[0] || me.data.display_name;
  }, [me.data]);

  const todayReport = useMemo(() => {
    if (!reports.data || !vesselId) return null;
    return reports.data.items.find((r) => r.vessel_id === vesselId && r.report_date === today) ?? null;
  }, [reports.data, vesselId, today]);

  const periodPMS = useMemo(() => {
    if (!pms.data || !vesselId) return [];
    return pms.data.items.filter((c) => c.vessel_id === vesselId && c.period === period);
  }, [pms.data, vesselId, period]);

  const openPMS = periodPMS.filter((c) => c.status !== "submitted");
  const unreadCount = unread.data?.count ?? 0;
  const reminderNotifs = (notifs.data?.items ?? []).filter(
    (n) =>
      !n.is_read &&
      (n.kind === "pms_reminder" || n.kind === "pms_monthly" || n.kind === "daily_missing"),
  );
  const statusLoading = vessels.isLoading || reports.isLoading || pms.isLoading;
  const statusError = vessels.isError || reports.isError || pms.isError;

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  if (me.isLoading || !me.data || me.data.role === "admin") {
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
      <header className="kkm-hero stack stack--sm">
        <p className="t-caption t-muted">{todayLabel()}</p>
        <h1 className="t-large-title">
          {greeting()}, {firstName}
        </h1>
        <p className="t-subhead t-secondary">Ringkasan hari ini & perawatan bulanan.</p>
      </header>

      {vessels.isError ? (
        <div className="banner" role="alert">
          <span className="banner__dot" aria-hidden="true" />
          <div>
            <p className="banner__title">Gagal memuat kapal</p>
            <p className="banner__body">Periksa koneksi, lalu muat ulang halaman.</p>
          </div>
        </div>
      ) : null}

      {(vessels.data?.items.length ?? 0) > 1 ? (
        <VesselPicker
          vessels={vessels.data?.items ?? []}
          value={vesselId}
          label="Kapal aktif"
          onChange={(id) => {
            setVesselId(id);
            setPreferredVesselId(id);
          }}
        />
      ) : vessels.data?.items[0] ? (
        <p className="t-footnote t-secondary">{vessels.data.items[0].name}</p>
      ) : null}

      <section className="kkm-status" aria-label="Status hari ini">
        {statusLoading ? (
          <article className="kkm-status__card">
            <p className="t-body t-secondary">Memuat status…</p>
          </article>
        ) : null}
        {statusError && !statusLoading ? (
          <article className="kkm-status__card" role="alert">
            <p className="kkm-status__value">Status tidak dapat dimuat</p>
            <p className="t-footnote t-secondary">Coba muat ulang. Aksi utama di bawah tetap tersedia.</p>
          </article>
        ) : null}
        {!statusLoading && !statusError ? (
          <>
            <article className={`kkm-status__card${todayReport ? " kkm-status__card--ok" : " kkm-status__card--warn"}`}>
              <p className="t-caption t-muted">Daily Report · {today}</p>
              <p className="kkm-status__value">{todayReport ? "Sudah dikirim" : "Belum lapor"}</p>
              <Link to={todayReport ? `/laporan/${todayReport.id}` : "/laporan"} className="btn btn--tinted">
                {todayReport ? "Lihat laporan" : "Isi sekarang"}
              </Link>
            </article>

            <article className={`kkm-status__card${openPMS.length === 0 ? " kkm-status__card--ok" : " kkm-status__card--warn"}`}>
              <p className="t-caption t-muted">PMS · {period}</p>
              {periodPMS.length === 0 ? (
                <p className="kkm-status__value">Belum ada checklist</p>
              ) : (
                <ul className="kkm-status__list">
                  {periodPMS.map((c) => (
                    <li key={c.id}>
                      <Link to={`/pms/${c.id}`} className="kkm-status__link">
                        <span>
                          {pmsDeptLabel(c.department)}
                          {c.item_count != null ? ` · ${c.done_count ?? 0}/${c.item_count}` : null}
                        </span>
                        <span className={pmsStatusBadge(c.status)}>{PMS_STATUS_LABELS[c.status] ?? c.status}</span>
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
              <Link to="/pms" className="btn btn--plain">
                {openPMS.length > 0 ? `${openPMS.length} belum selesai` : "Buka PMS"}
                {unreadCount > 0 ? ` · ${unreadCount} notifikasi` : ""}
              </Link>
            </article>
          </>
        ) : null}
      </section>

      {reminderNotifs.length > 0 ? (
        <section className="stack stack--sm">
          <p className="list-header">Pengingat</p>
          {reminderNotifs.slice(0, 3).map((n) => (
            <div key={n.id} className="banner island--elevated">
              <span className="banner__dot" aria-hidden="true" />
              <div className="stack stack--sm" style={{ flex: 1 }}>
                <p className="banner__title">{n.title}</p>
                <p className="banner__body">{n.body}</p>
                {n.kind === "daily_missing" ? (
                  <Link to="/laporan" className="btn btn--tinted">
                    Isi laporan
                  </Link>
                ) : n.ref_id ? (
                  <Link to={`/pms/${n.ref_id}`} className="btn btn--tinted">
                    Lanjutkan
                  </Link>
                ) : null}
              </div>
            </div>
          ))}
        </section>
      ) : null}

      <section className="kkm-actions" aria-label="Aksi utama">
        <Link to="/laporan" className="kkm-tile kkm-tile--primary">
          <span className="kkm-tile__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24">
              <path
                fill="currentColor"
                d="M9 3.5h6a1.5 1.5 0 0 1 1.5 1.5v1H18a2 2 0 0 1 2 2V19a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1.5V5A1.5 1.5 0 0 1 9 3.5Zm0 2.5V5h6v1H9Zm1 4h4a1 1 0 1 1 0 2h-4a1 1 0 1 1 0-2Zm0 4h6a1 1 0 1 1 0 2h-6a1 1 0 1 1 0-2Z"
              />
            </svg>
          </span>
          <span className="kkm-tile__body">
            <span className="kkm-tile__title">Daily Report</span>
            <span className="kkm-tile__sub">Isi / perbarui cek harian</span>
          </span>
          <span className="kkm-tile__chev" aria-hidden="true">
            ›
          </span>
        </Link>

        <Link to="/riwayat" className="kkm-tile">
          <span className="kkm-tile__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24">
              <path
                fill="currentColor"
                d="M12 2.5a9.5 9.5 0 1 1 0 19 9.5 9.5 0 0 1 0-19Zm0 2a7.5 7.5 0 1 0 0 15 7.5 7.5 0 0 0 0-15Zm.75 3.25v4.06l2.72 1.57a1 1 0 1 1-1 1.74l-3.22-1.86A1 1 0 0 1 11 12V7.75a1 1 0 0 1 1.75-.5Z"
              />
            </svg>
          </span>
          <span className="kkm-tile__body">
            <span className="kkm-tile__title">Riwayat</span>
            <span className="kkm-tile__sub">Laporan yang sudah dikirim</span>
          </span>
          <span className="kkm-tile__chev" aria-hidden="true">
            ›
          </span>
        </Link>

        <Link to="/pms" className="kkm-tile">
          <span className="kkm-tile__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24">
              <path
                fill="currentColor"
                d="M4 16.5 12 4l8 12.5H4Zm2.4-1.5h11.2L12 7.6 6.4 15ZM3 19h18v2H3v-2Z"
              />
            </svg>
          </span>
          <span className="kkm-tile__body">
            <span className="kkm-tile__title">Checklist PMS</span>
            <span className="kkm-tile__sub">Engine & Deck · notifikasi & koreksi</span>
          </span>
          {unreadCount > 0 ? (
            <span className="badge badge--danger">{unreadCount > 9 ? "9+" : unreadCount}</span>
          ) : (
            <span className="kkm-tile__chev" aria-hidden="true">
              ›
            </span>
          )}
        </Link>
      </section>
    </AppChrome>
  );
}
