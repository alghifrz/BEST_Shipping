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
import {
  currentPeriodWIB,
  fetchAdminPMS,
  pmsDeptLabel,
  PMS_STATUS_LABELS,
  pmsStatusBadge,
} from "../api/pms";
import { fetchVessels } from "../api/vessels";
import { AdminShell } from "../components/AdminShell";
import { BarChart, ChartLegend, DonutChart, HBarList } from "../components/charts";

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

function daysAgoWIB(n: number): string {
  const d = new Date();
  d.setDate(d.getDate() - n);
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Jakarta",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(d);
}

function shortDayLabel(isoDate: string): string {
  const [y, m, d] = isoDate.split("-").map(Number);
  const dt = new Date(Date.UTC(y, m - 1, d, 4));
  return new Intl.DateTimeFormat("id-ID", { weekday: "short", timeZone: "Asia/Jakarta" }).format(dt);
}

export function AdminDashboardPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const today = todayWIB();
  const period = currentPeriodWIB();
  const from7 = daysAgoWIB(6);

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
  const todayReports = useQuery({
    queryKey: ["daily-reports", "admin", "today", today],
    queryFn: () => fetchAdminReports({ from: today, to: today, limit: 50 }),
    enabled: me.data?.role === "admin",
  });
  const weekReports = useQuery({
    queryKey: ["daily-reports", "admin", "week", from7, today],
    queryFn: () => fetchAdminReports({ from: from7, to: today, limit: 200 }),
    enabled: me.data?.role === "admin",
  });
  const pms = useQuery({
    queryKey: ["pms", "admin", period],
    queryFn: () => fetchAdminPMS(period),
    enabled: me.data?.role === "admin",
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/laporan", { replace: true });
  }, [me.data, navigate]);

  const stats = useMemo(() => {
    const vesselCount = vessels.data?.items.length ?? 0;
    const missingCount = missing.data?.items.length ?? 0;
    const reportedToday = todayReports.data?.items.length ?? 0;
    const compliance =
      vesselCount === 0 ? 0 : Math.round(((vesselCount - missingCount) / vesselCount) * 100);

    const byOps = { bisa_berlayar: 0, perlu_pemeriksaan: 0, tidak_bisa_berlayar: 0 };
    for (const r of todayReports.data?.items ?? []) {
      if (r.operational_status in byOps) {
        byOps[r.operational_status as keyof typeof byOps] += 1;
      }
    }

    const pmsItems = pms.data?.items ?? [];
    const pmsByStatus = { created: 0, partial: 0, submitted: 0 };
    for (const c of pmsItems) {
      if (c.status in pmsByStatus) pmsByStatus[c.status as keyof typeof pmsByStatus] += 1;
    }

    const dayKeys: string[] = [];
    for (let i = 6; i >= 0; i--) dayKeys.push(daysAgoWIB(i));
    const countByDay: Record<string, number> = Object.fromEntries(dayKeys.map((k) => [k, 0]));
    for (const r of weekReports.data?.items ?? []) {
      if (r.report_date in countByDay) countByDay[r.report_date] += 1;
    }
    const weekBars = dayKeys.map((k) => ({
      label: shortDayLabel(k),
      value: countByDay[k],
      color: k === today ? "var(--color-secondary)" : "var(--color-primary)",
    }));

    return {
      vesselCount,
      missingCount,
      reportedToday,
      compliance,
      byOps,
      pmsTotal: pmsItems.length,
      pmsDone: pmsByStatus.submitted,
      pmsByStatus,
      weekBars,
    };
  }, [vessels.data, missing.data, todayReports.data, weekReports.data, pms.data, today]);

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

  const dashLoading =
    vessels.isLoading || missing.isLoading || todayReports.isLoading || weekReports.isLoading || pms.isLoading;
  const dashError = vessels.isError || missing.isError || todayReports.isError || pms.isError;

  const opsSlices = [
    { label: "Bisa berlayar", value: stats.byOps.bisa_berlayar, color: "var(--color-tertiary)" },
    { label: "Perlu pemeriksaan", value: stats.byOps.perlu_pemeriksaan, color: "var(--color-secondary)" },
    { label: "Tidak bisa berlayar", value: stats.byOps.tidak_bisa_berlayar, color: "var(--danger)" },
  ];
  const coverageSlices = [
    { label: "Sudah lapor", value: stats.reportedToday, color: "var(--color-primary)" },
    { label: "Belum lapor", value: stats.missingCount, color: "var(--color-secondary)" },
  ];

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <header className="admin-hero row row--between row--wrap">
        <div className="stack stack--sm">
          <h1 className="t-title-1">{greetingName(me.data.display_name)}</h1>
          <p className="t-subhead t-secondary">Monitoring armada · {today}</p>
        </div>
        {dashLoading ? (
          <span className="badge">Memuat…</span>
        ) : dashError ? (
          <span className="badge badge--danger">Sebagian data gagal dimuat</span>
        ) : stats.missingCount > 0 ? (
          <Link to="/admin/laporan" className="btn btn--tinted">
            {stats.missingCount} kapal belum lapor
          </Link>
        ) : (
          <span className="badge badge--success">Kepatuhan harian lengkap</span>
        )}
      </header>

      {dashError ? (
        <div className="banner" role="alert">
          <span className="banner__dot" aria-hidden="true" />
          <div>
            <p className="banner__title">Gagal memuat ringkasan</p>
            <p className="banner__body">Muat ulang halaman atau buka menu Laporan / PMS secara langsung.</p>
          </div>
        </div>
      ) : null}

      {dashLoading ? (
        <section className="island">
          <p className="t-body t-secondary">Memuat ringkasan armada…</p>
        </section>
      ) : (
      <section className="kpi-strip">
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">Kepatuhan hari ini</p>
          <p className="t-large-title t-num">{stats.compliance}%</p>
          <div className="progress" style={{ ["--value" as string]: stats.compliance }}>
            <div className="progress__bar" />
          </div>
          <p className="t-footnote t-secondary">
            {stats.reportedToday} dari {stats.vesselCount} kapal aktif
          </p>
        </article>
        <article className={`island kpi-strip__item${stats.missingCount > 0 ? " island--accent" : ""}`}>
          <p className="t-caption" style={stats.missingCount > 0 ? { color: "rgba(255,255,255,0.88)" } : undefined}>
            Belum lapor
          </p>
          <p className="t-large-title t-num">{stats.missingCount}</p>
          <p
            className="t-footnote"
            style={stats.missingCount > 0 ? { color: "rgba(255,255,255,0.9)" } : undefined}
          >
            {stats.missingCount === 0
              ? "Semua kapal sudah melapor"
              : (missing.data?.items.map((v) => v.name).join(" · ") ?? "")}
          </p>
        </article>
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">Laporan masuk</p>
          <p className="t-large-title t-num">{stats.reportedToday}</p>
          <p className="t-footnote t-secondary">Hari ini (WIB)</p>
        </article>
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">PMS {period}</p>
          <p className="t-large-title t-num">
            {stats.pmsDone}
            <span className="t-title-3 t-secondary">/{stats.pmsTotal}</span>
          </p>
          <p className="t-footnote t-secondary">checklist selesai</p>
        </article>
      </section>
      )}

      {!dashLoading ? (
      <section className="dash-grid">
        <article className="island dash-panel stack">
          <div className="row row--between">
            <div>
              <h2 className="t-headline">Cakupan laporan</h2>
              <p className="t-footnote t-muted">Sudah vs belum lapor hari ini</p>
            </div>
          </div>
          <div className="dash-panel__chart">
            <DonutChart
              slices={coverageSlices}
              centerLabel={`${stats.compliance}%`}
              centerSub="kepatuhan"
            />
            <ChartLegend
              items={coverageSlices.map((s) => ({ label: s.label, color: s.color, value: s.value }))}
            />
          </div>
        </article>

        <article className="island dash-panel stack">
          <div>
            <h2 className="t-headline">Status operasional</h2>
            <p className="t-footnote t-muted">Distribusi laporan hari ini</p>
          </div>
          <div className="dash-panel__chart">
            <DonutChart
              slices={opsSlices}
              centerLabel={String(stats.reportedToday)}
              centerSub="laporan"
            />
            <ChartLegend
              items={opsSlices.map((s) => ({ label: s.label, color: s.color, value: s.value }))}
            />
          </div>
        </article>

        <article className="island dash-panel dash-panel--wide stack">
          <div className="row row--between">
            <div>
              <h2 className="t-headline">Tren 7 hari</h2>
              <p className="t-footnote t-muted">Jumlah laporan masuk per hari</p>
            </div>
            <span className="badge badge--info">{stats.vesselCount} kapal aktif</span>
          </div>
          <BarChart points={stats.weekBars} maxValue={Math.max(stats.vesselCount, 1)} />
        </article>

        <article className="island dash-panel stack">
          <div className="row row--between">
            <div>
              <h2 className="t-headline">Progress PMS</h2>
              <p className="t-footnote t-muted">Periode {period}</p>
            </div>
            <Link to="/admin/pms" className="btn btn--plain">
              Detail
            </Link>
          </div>
          {stats.pmsTotal === 0 ? (
            <p className="t-body t-secondary">Belum ada checklist. Generate di menu PMS.</p>
          ) : (
            <HBarList
              rows={[
                {
                  label: "Selesai",
                  value: stats.pmsByStatus.submitted,
                  max: stats.pmsTotal,
                  color: "var(--color-tertiary)",
                  detail: `${stats.pmsByStatus.submitted}/${stats.pmsTotal}`,
                },
                {
                  label: "Sebagian",
                  value: stats.pmsByStatus.partial,
                  max: stats.pmsTotal,
                  color: "var(--color-secondary)",
                  detail: `${stats.pmsByStatus.partial}/${stats.pmsTotal}`,
                },
                {
                  label: "Belum dibuka",
                  value: stats.pmsByStatus.created,
                  max: stats.pmsTotal,
                  color: "var(--color-primary)",
                  detail: `${stats.pmsByStatus.created}/${stats.pmsTotal}`,
                },
              ]}
            />
          )}
          {pms.data && pms.data.items.some((c) => c.status !== "submitted") ? (
            <div className="row row--wrap" style={{ marginTop: "var(--space-2)" }}>
              {pms.data.items
                .filter((c) => c.status !== "submitted")
                .map((c) => (
                  <Link key={c.id} to={`/admin/pms/${c.id}`} className="chip-link">
                    <span>
                      {c.vessel_name} · {pmsDeptLabel(c.department)}
                    </span>
                    <span className={pmsStatusBadge(c.status)}>
                      {PMS_STATUS_LABELS[c.status] ?? c.status}
                    </span>
                  </Link>
                ))}
            </div>
          ) : pms.data && pms.data.items.length > 0 ? (
            <p className="t-footnote t-secondary">Semua checklist bulan ini sudah selesai.</p>
          ) : null}
        </article>
      </section>
      ) : null}

      <section className="island stack">
        <div className="row row--between">
          <div>
            <h2 className="t-headline">Laporan hari ini</h2>
            <p className="t-footnote t-muted">
              {todayReports.isLoading ? "…" : `${stats.reportedToday} entri`}
            </p>
          </div>
          <Link to="/admin/laporan" className="btn btn--plain">
            Semua laporan
          </Link>
        </div>
        {todayReports.isLoading ? <p className="t-body t-secondary">Memuat…</p> : null}
        {todayReports.isError ? (
          <p className="t-body t-secondary" role="alert">
            Gagal memuat daftar laporan.
          </p>
        ) : null}
        {todayReports.data && todayReports.data.items.length === 0 ? (
          <p className="t-body t-secondary">Belum ada laporan masuk hari ini.</p>
        ) : null}
        {todayReports.data && todayReports.data.items.length > 0 ? (
          <div className="table-wrap table-wrap--flush">
            <table className="table">
              <thead>
                <tr>
                  <th>Kapal</th>
                  <th>Pemeriksa</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {todayReports.data.items.map((r) => (
                  <tr key={r.id}>
                    <td>
                      <Link to={`/admin/laporan/${r.id}`}>{r.vessel_name}</Link>
                    </td>
                    <td>{r.inspector_name}</td>
                    <td>
                      <span className={opsBadgeClass(r.operational_status)}>
                        {OPS_LABELS[r.operational_status] ?? r.operational_status}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}
      </section>
    </AdminShell>
  );
}
