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
          <p className="t-body t-secondary">Memuat…</p>
        </div>
      </main>
    );
  }

  const backTo = me.data.role === "admin" ? "/admin/laporan" : "/riwayat";

  return (
    <Shell me={me.data} onLogout={onLogout}>
      <p>
        <Link to={backTo} className="btn btn--plain" style={{ paddingInline: 0 }}>
          ← Kembali
        </Link>
      </p>

      {detail.isLoading ? <p className="t-body t-secondary">Memuat…</p> : null}
      {detail.isError ? (
        <p className="field__error" role="alert">
          {detail.error instanceof ApiError ? detail.error.message : "Gagal memuat laporan."}
        </p>
      ) : null}

      {detail.data ? (
        <>
          <header className="stack stack--sm">
            <p className="t-caption t-muted">Laporan cek harian PM</p>
            <h1 className="t-title-1">{detail.data.vessel_name}</h1>
            <p className="t-subhead t-secondary">
              {detail.data.report_date}
              {detail.data.check_time ? ` · ${detail.data.check_time}` : ""}
            </p>
            {detail.data.barge_name ? (
              <p className="t-body t-secondary">Tongkang: {detail.data.barge_name}</p>
            ) : null}
            <p className="t-body t-secondary">Dibuat oleh: {detail.data.inspector_name}</p>
            <span className={opsBadgeClass(detail.data.operational_status)}>
              {OPS_LABELS[detail.data.operational_status] ?? detail.data.operational_status}
            </span>
          </header>

          <section className="island stack stack--sm">
            <p className="t-caption t-muted">Kondisi operasional</p>
            <p className="t-body">
              ME: {STATUS_LABELS[detail.data.status_me] ?? detail.data.status_me}
            </p>
            <p className="t-body">
              AE: {STATUS_LABELS[detail.data.status_ae] ?? detail.data.status_ae}
            </p>
            <p className="t-body">
              Steering: {STATUS_LABELS[detail.data.status_steering] ?? detail.data.status_steering}
            </p>
            {detail.data.remarks ? (
              <p className="t-body t-secondary">Keterangan: {detail.data.remarks}</p>
            ) : null}
            <p className="t-body t-secondary">
              RH — ME/P: {detail.data.rh_me_p ?? "—"} · ME/S: {detail.data.rh_me_s ?? "—"} · AE/P:{" "}
              {detail.data.rh_ae_1 ?? "—"} · AE/S: {detail.data.rh_ae_2 ?? "—"}
            </p>
          </section>

          <section className="stack stack--sm">
            <p className="list-header">Bagian dicek</p>
            <div className="list">
              {detail.data.items.map((it, idx) => (
                <div key={it.code} className="list__row list__row--stack">
                  <div className="row row--between">
                    <span className="list__title">
                      {idx + 1}. {it.label}
                    </span>
                    <span className={it.value === "baik" ? "badge badge--success" : "badge badge--danger"}>
                      {STATUS_LABELS[it.value] ?? it.value}
                    </span>
                  </div>
                  {it.remarks ? <span className="list__detail">{it.remarks}</span> : null}
                </div>
              ))}
            </div>
          </section>

          <section className="island stack stack--sm">
            <p className="t-caption t-muted">Foto bukti</p>
            {(detail.data.photos ?? []).length === 0 ? (
              <p className="t-footnote t-secondary">Belum ada foto.</p>
            ) : (
              <div className="row row--wrap">
                {(detail.data.photos ?? []).map((p) => (
                  <a key={p.id} href={p.url} target="_blank" rel="noreferrer">
                    <img
                      src={p.url}
                      alt={p.original_name || "foto"}
                      style={{ width: "6.5rem", height: "6.5rem", objectFit: "cover", borderRadius: "12px" }}
                    />
                  </a>
                ))}
              </div>
            )}
            {me.data.role === "kkm" ? (
              <div className="field">
                <label className="field__label" htmlFor="photo">
                  Unggah foto (JPEG/PNG/WebP, maks 8 MB)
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
            <Link to="/laporan" className="btn btn--block">
              Edit / kirim ulang hari ini
            </Link>
          ) : null}
        </>
      ) : null}
    </Shell>
  );
}
