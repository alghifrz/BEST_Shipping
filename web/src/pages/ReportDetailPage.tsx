import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState, type ReactNode } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { fetchMe, logout, type Principal } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchDailyReport,
  OPS_LABELS,
  opsBadgeClass,
  STATUS_LABELS,
  uploadDailyReportPhoto,
} from "../api/dailyReport";
import { AdminPageHeader } from "../components/AdminPageHeader";
import { AdminShell } from "../components/AdminShell";
import { AppChrome } from "../components/AppChrome";

function Shell({
  me,
  onLogout,
  children,
}: {
  me: Principal;
  onLogout: () => void;
  children: ReactNode;
}) {
  if (me.role === "admin") {
    return (
      <AdminShell me={me} onLogout={onLogout}>
        {children}
      </AdminShell>
    );
  }
  return (
    <AppChrome me={me} onLogout={onLogout}>
      {children}
    </AppChrome>
  );
}

function machineStatusBadge(value: string) {
  const cls = value === "baik" ? "badge badge--success" : "badge badge--danger";
  return <span className={cls}>{STATUS_LABELS[value] ?? value}</span>;
}

function rhValue(value: string | null) {
  return value?.trim() ? value : "—";
}

export function ReportDetailPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const detail = useQuery({
    queryKey: ["daily-reports", id],
    queryFn: () => fetchDailyReport(id),
    enabled: !!me.data && !!id,
  });
  const [photoErr, setPhotoErr] = useState<string | null>(null);

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  const upload = useMutation({
    mutationFn: (file: File) => uploadDailyReportPhoto(id, file),
    onSuccess: async () => {
      setPhotoErr(null);
      await detail.refetch();
    },
    onError: (e) => {
      setPhotoErr(e instanceof ApiError ? e.message : "Gagal unggah foto.");
    },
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
          <p className="t-footnote t-secondary">Memuat…</p>
        </div>
      </main>
    );
  }

  const report = detail.data;
  const isAdmin = me.data.role === "admin";

  return (
    <Shell me={me.data} onLogout={onLogout}>
      {detail.isLoading ? (
        <p className="t-footnote t-secondary">Memuat laporan…</p>
      ) : null}
      {detail.isError ? (
        <p className="field__error" role="alert">
          {detail.error instanceof ApiError ? detail.error.message : "Gagal memuat laporan."}
        </p>
      ) : null}

      {report ? (
        <div className={`daily-form report-detail${isAdmin ? " report-detail--admin" : ""}`}>
          {isAdmin ? (
            <AdminPageHeader
              eyebrow={`Laporan cek harian · ${report.report_date}`}
              title={report.vessel_name}
              description={
                <>
                  {report.check_time ? `Pemeriksaan pukul ${report.check_time}` : "Waktu pemeriksaan tidak dicatat"}
                  {report.barge_name ? ` · Tongkang ${report.barge_name}` : ""}
                  <span className="t-footnote t-secondary"> · oleh {report.inspector_name}</span>
                </>
              }
              actions={
                <span className={opsBadgeClass(report.operational_status)}>
                  {OPS_LABELS[report.operational_status] ?? report.operational_status}
                </span>
              }
            />
          ) : (
            <header className="daily-page-header">
              <p>Laporan cek harian · {report.report_date}</p>
              <h1>{report.vessel_name}</h1>
              <p>
                {report.check_time ? `Pemeriksaan pukul ${report.check_time}` : "Waktu pemeriksaan tidak dicatat"}
                {report.barge_name ? ` · Tongkang ${report.barge_name}` : ""}
              </p>
              <div className="daily-page-header__meta">
                <span className={opsBadgeClass(report.operational_status)}>
                  {OPS_LABELS[report.operational_status] ?? report.operational_status}
                </span>
                <span className="t-footnote t-secondary">oleh {report.inspector_name}</span>
              </div>
            </header>
          )}

          <section className="daily-form-card daily-form-section" aria-labelledby="report-machines">
            <div className="daily-section-heading">
              <div>
                <p>Kondisi</p>
                <h2 id="report-machines">Mesin dan kemudi</h2>
              </div>
            </div>
            <div className="report-machine-grid">
              <div className="report-machine-cell">
                <span>ME</span>
                {machineStatusBadge(report.status_me)}
              </div>
              <div className="report-machine-cell">
                <span>AE</span>
                {machineStatusBadge(report.status_ae)}
              </div>
              <div className="report-machine-cell">
                <span>Kemudi</span>
                {machineStatusBadge(report.status_steering)}
              </div>
            </div>
            {report.remarks ? (
              <p className="report-remarks">{report.remarks}</p>
            ) : null}
          </section>

          <section className="daily-form-card daily-form-section" aria-labelledby="report-rh">
            <div className="daily-section-heading">
              <div>
                <p>Opsional</p>
                <h2 id="report-rh">Running hours</h2>
              </div>
            </div>
            <div className="report-kv report-kv--rh">
              <div className="report-kv__rh">
                <span className="report-kv__label">ME/P</span>
                <span className="report-kv__value t-num">{rhValue(report.rh_me_p)}</span>
              </div>
              <div className="report-kv__rh">
                <span className="report-kv__label">ME/S</span>
                <span className="report-kv__value t-num">{rhValue(report.rh_me_s)}</span>
              </div>
              <div className="report-kv__rh">
                <span className="report-kv__label">AE/P</span>
                <span className="report-kv__value t-num">{rhValue(report.rh_ae_1)}</span>
              </div>
              <div className="report-kv__rh">
                <span className="report-kv__label">AE/S</span>
                <span className="report-kv__value t-num">{rhValue(report.rh_ae_2)}</span>
              </div>
            </div>
          </section>

          <section className="daily-form-section" aria-labelledby="report-checklist">
            <div className="daily-section-heading">
              <div>
                <p>Checklist</p>
                <h2 id="report-checklist">Bagian dicek</h2>
              </div>
              <span className="t-footnote t-muted">{report.items.length} item</span>
            </div>
            <div className="list">
              {report.items.map((it, idx) => (
                <div key={it.code} className="list__row list__row--stack">
                  <div className="row row--between row--start">
                    <span className="list__title">
                      <span className="report-checklist__num">{idx + 1}.</span> {it.label}
                    </span>
                    {machineStatusBadge(it.value)}
                  </div>
                  {it.remarks ? <span className="list__detail">{it.remarks}</span> : null}
                </div>
              ))}
            </div>
          </section>

          <section className="daily-form-card daily-form-section" aria-labelledby="report-photos">
            <div className="daily-section-heading">
              <div>
                <p>Bukti</p>
                <h2 id="report-photos">Foto lampiran</h2>
              </div>
            </div>
            {(report.photos ?? []).length === 0 ? (
              <p className="t-footnote t-secondary">Belum ada foto.</p>
            ) : (
              <div className="report-photo-grid">
                {(report.photos ?? []).map((p) => (
                  <a
                    key={p.id}
                    className="report-photo-thumb"
                    href={p.url}
                    target="_blank"
                    rel="noreferrer"
                  >
                    <img src={p.url} alt={p.original_name || "Foto lampiran"} />
                  </a>
                ))}
              </div>
            )}
            {me.data.role === "kkm" ? (
              <div className="field">
                <label className="field__label" htmlFor="photo">
                  Unggah foto (JPEG/PNG/WebP, maks. 8 MB)
                </label>
                <input
                  id="photo"
                  className="input"
                  type="file"
                  accept="image/jpeg,image/png,image/webp"
                  disabled={upload.isPending}
                  onChange={(e) => {
                    const f = e.target.files?.[0];
                    if (f) upload.mutate(f);
                    e.target.value = "";
                  }}
                />
              </div>
            ) : null}
            {photoErr ? (
              <p className="field__error" role="alert">
                {photoErr}
              </p>
            ) : null}
          </section>

          {me.data.role === "kkm" ? (
            <div className="report-detail-actions">
              <Link to="/laporan" className="btn btn--tinted btn--block">
                Edit atau kirim ulang hari ini
              </Link>
            </div>
          ) : null}
        </div>
      ) : null}
    </Shell>
  );
}