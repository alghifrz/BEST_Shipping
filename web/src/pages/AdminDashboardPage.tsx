import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchAdminReports,
  fetchMissingToday,
  OPS_LABELS,
  opsBadgeClass,
  todayWIB,
} from "../api/dailyReport";
import { fetchVessels } from "../api/vessels";
import { AdminPageHeader } from "../components/AdminPageHeader";
import { AdminShell } from "../components/AdminShell";

function greetingName(name: string): string {
  const hour = Number(
    new Intl.DateTimeFormat("en-GB", {
      timeZone: "Asia/Jakarta",
      hour: "2-digit",
      hour12: false,
    }).format(new Date()),
  );
  const first = name.split(" ")[0] || name;
  if (hour < 11) return `Selamat pagi, ${first}`;
  if (hour < 15) return `Selamat siang, ${first}`;
  if (hour < 18) return `Selamat sore, ${first}`;
  return `Selamat malam, ${first}`;
}

function todayLongLabel(): string {
  return new Intl.DateTimeFormat("id-ID", {
    timeZone: "Asia/Jakarta",
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  }).format(new Date());
}

export function AdminDashboardPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const today = todayWIB();
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: me.data?.role === "admin",
  });
  const missing = useQuery({
    queryKey: ["daily-reports", "missing-today"],
    queryFn: fetchMissingToday,
    enabled: me.data?.role === "admin",
  });
  const reports = useQuery({
    queryKey: ["daily-reports", "admin", "today", today],
    queryFn: () => fetchAdminReports({ from: today, to: today, limit: 100 }),
    enabled: me.data?.role === "admin",
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/", { replace: true });
  }, [me.data, navigate]);

  const stats = useMemo(() => {
    const vesselCount = vessels.data?.items.length ?? 0;
    const missingCount = missing.data?.items.length ?? 0;
    const reportCount = reports.data?.items.length ?? 0;
    const compliance = vesselCount === 0
      ? 0
      : Math.round(((vesselCount - missingCount) / vesselCount) * 100);
    const byOps = {
      bisa_berlayar: 0,
      perlu_pemeriksaan: 0,
      tidak_bisa_berlayar: 0,
    };
    for (const report of reports.data?.items ?? []) {
      if (report.operational_status in byOps) {
        byOps[report.operational_status as keyof typeof byOps] += 1;
      }
    }
    return { vesselCount, missingCount, reportCount, compliance, byOps };
  }, [vessels.data, missing.data, reports.data]);

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  if (!me.data) {
    return (
      <main className="container page">
        <div className="island">
          <p className="t-body t-secondary">Memuat dashboard…</p>
        </div>
      </main>
    );
  }

  const loading = vessels.isLoading || missing.isLoading || reports.isLoading;
  const hasError = vessels.isError || missing.isError || reports.isError;
  const attentionCount = stats.byOps.perlu_pemeriksaan + stats.byOps.tidak_bisa_berlayar;

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <AdminPageHeader
        eyebrow={todayLongLabel()}
        title={greetingName(me.data.display_name)}
        description="Ringkasan operasional armada hari ini."
        actions={
          !loading && stats.missingCount > 0 ? (
            <Link to="/admin/laporan" className="btn btn--tinted">
              {stats.missingCount} kapal belum lapor
            </Link>
          ) : null
        }
      />

      {hasError ? (
        <div className="admin-dashboard-alert" role="alert">
          <div>
            <strong>Sebagian data belum dapat dimuat</strong>
            <span>Periksa koneksi atau buka halaman laporan secara langsung.</span>
          </div>
          <button
            type="button"
            className="btn btn--tinted"
            onClick={() => {
              vessels.refetch();
              missing.refetch();
              reports.refetch();
            }}
          >
            Muat ulang
          </button>
        </div>
      ) : null}

      {loading ? (
        <section className="admin-dashboard-loading" role="status">
          Menghitung ringkasan armada…
        </section>
      ) : (
        <>
          <section className="admin-overview" aria-label="Ringkasan hari ini">
            <article className="admin-overview__primary">
              <div>
                <p>Kepatuhan laporan</p>
                <strong className="t-num">{stats.compliance}%</strong>
                <span>{stats.reportCount} dari {stats.vesselCount} kapal sudah melapor</span>
              </div>
              <div className="progress" style={{ ["--value" as string]: stats.compliance }}>
                <div className="progress__bar" />
              </div>
            </article>

            <article className="admin-overview__metric">
              <p>Laporan masuk</p>
              <strong className="t-num">{stats.reportCount}</strong>
              <span>hari ini</span>
            </article>

            <article className={`admin-overview__metric${stats.missingCount > 0 ? " admin-overview__metric--attention" : ""}`}>
              <p>Belum lapor</p>
              <strong className="t-num">{stats.missingCount}</strong>
              <span>{stats.missingCount === 0 ? "semua lengkap" : "kapal"}</span>
            </article>

            <article className={`admin-overview__metric${attentionCount > 0 ? " admin-overview__metric--danger" : ""}`}>
              <p>Perlu perhatian</p>
              <strong className="t-num">{attentionCount}</strong>
              <span>status operasional</span>
            </article>
          </section>

          <section className="admin-operations-grid">
            <article className="admin-dashboard-panel">
              <div className="admin-panel-heading">
                <div>
                  <p>Kepatuhan harian</p>
                  <h2>Kapal belum lapor</h2>
                </div>
                <span className={stats.missingCount > 0 ? "badge badge--warning" : "badge badge--success"}>
                  {stats.missingCount}
                </span>
              </div>
              {stats.missingCount === 0 ? (
                <div className="admin-panel-empty">
                  <strong>Semua kapal sudah melapor</strong>
                  <span>Tidak ada tindak lanjut untuk hari ini.</span>
                </div>
              ) : (
                <ul className="admin-missing-vessels">
                  {(missing.data?.items ?? []).map((vessel) => (
                    <li key={vessel.id}>
                      <span>{vessel.name}</span>
                      <span>Belum lapor</span>
                    </li>
                  ))}
                </ul>
              )}
              <Link to="/admin/laporan" className="admin-panel-link">Buka monitoring laporan</Link>
            </article>

            <article className="admin-dashboard-panel">
              <div className="admin-panel-heading">
                <div>
                  <p>Laporan hari ini</p>
                  <h2>Status operasional</h2>
                </div>
              </div>
              <div className="admin-ops-list">
                <StatusRow label="Bisa berlayar" value={stats.byOps.bisa_berlayar} tone="success" />
                <StatusRow label="Perlu pemeriksaan" value={stats.byOps.perlu_pemeriksaan} tone="warning" />
                <StatusRow label="Tidak bisa berlayar" value={stats.byOps.tidak_bisa_berlayar} tone="danger" />
              </div>
            </article>
          </section>
        </>
      )}

      <section className="admin-dashboard-panel">
        <div className="admin-panel-heading admin-panel-heading--action">
          <div>
            <p>{today}</p>
            <h2>Laporan terbaru</h2>
          </div>
          <Link to="/admin/laporan" className="btn btn--plain">Semua laporan</Link>
        </div>

        {reports.isLoading ? <p className="t-body t-secondary">Memuat laporan…</p> : null}
        {reports.isError ? <p className="field__error" role="alert">Gagal memuat laporan hari ini.</p> : null}
        {reports.data && reports.data.items.length === 0 ? (
          <div className="admin-panel-empty">
            <strong>Belum ada laporan masuk</strong>
            <span>Laporan KKM akan muncul di sini.</span>
          </div>
        ) : null}
        {reports.data && reports.data.items.length > 0 ? (
          <div className="table-wrap table-wrap--flush">
            <table className="table">
              <thead>
                <tr>
                  <th>Kapal</th>
                  <th>Pemeriksa</th>
                  <th>Status operasional</th>
                  <th>Waktu masuk</th>
                </tr>
              </thead>
              <tbody>
                {reports.data.items.map((report) => (
                  <tr key={report.id}>
                    <td><Link to={`/admin/laporan/${report.id}`}>{report.vessel_name}</Link></td>
                    <td>{report.inspector_name}</td>
                    <td>
                      <span className={opsBadgeClass(report.operational_status)}>
                        {OPS_LABELS[report.operational_status] ?? report.operational_status}
                      </span>
                    </td>
                    <td className="num">
                      {new Intl.DateTimeFormat("id-ID", {
                        timeZone: "Asia/Jakarta",
                        hour: "2-digit",
                        minute: "2-digit",
                      }).format(new Date(report.submitted_at))}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}
      </section>

      <section className="admin-quick-actions" aria-label="Akses cepat">
        <Link to="/admin/laporan">
          <span>Laporan armada</span>
          <small>Filter dan buka detail laporan</small>
        </Link>
        <Link to="/admin/akun">
          <span>Akun KKM</span>
          <small>Kelola akun dan penugasan kapal</small>
        </Link>
      </section>
    </AdminShell>
  );
}

function StatusRow({ label, value, tone }: { label: string; value: number; tone: string }) {
  return (
    <div className="admin-ops-row">
      <span className={`admin-ops-row__mark admin-ops-row__mark--${tone}`} aria-hidden="true" />
      <span>{label}</span>
      <strong className="t-num">{value}</strong>
    </div>
  );
}
