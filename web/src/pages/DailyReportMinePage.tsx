import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { fetchMyReports, OPS_LABELS, opsBadgeClass } from "../api/dailyReport";
import { AppChrome } from "../components/AppChrome";

export function DailyReportMinePage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const mine = useQuery({
    queryKey: ["daily-reports", "mine"],
    queryFn: () => fetchMyReports(50),
    enabled: me.data?.role === "kkm",
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "admin") {
      navigate("/admin/laporan", { replace: true });
    }
  }, [me.data, navigate]);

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
        <p className="t-caption t-muted">Riwayat</p>
        <h1 className="t-title-1">Laporan saya</h1>
        <p className="t-subhead t-secondary">Daftar laporan harian kapal yang ditugaskan.</p>
      </header>

      {mine.isLoading ? <p className="t-body t-secondary">Memuat…</p> : null}
      {mine.isError ? (
        <p className="field__error" role="alert">
          {mine.error instanceof ApiError ? mine.error.message : "Gagal memuat riwayat."}
        </p>
      ) : null}

      {mine.data && mine.data.items.length === 0 ? (
        <div className="island empty">
          <p className="empty__title">Belum ada laporan</p>
          <p className="t-body t-secondary">Kirim laporan pertama dari tab Laporan.</p>
          <Link to="/laporan" className="btn" style={{ marginTop: "1rem" }}>
            Isi laporan
          </Link>
        </div>
      ) : null}

      {mine.data && mine.data.items.length > 0 ? (
        <div className="list">
          {mine.data.items.map((r) => (
            <Link key={r.id} to={`/laporan/${r.id}`} className="list__row">
              <div className="stack stack--sm" style={{ flex: 1, minWidth: 0 }}>
                <span className="list__title">{r.report_date}</span>
                <span className="list__detail">
                  {r.vessel_name} · {r.inspector_name}
                </span>
              </div>
              <span className={opsBadgeClass(r.operational_status)}>
                {OPS_LABELS[r.operational_status] ?? r.operational_status}
              </span>
            </Link>
          ))}
        </div>
      ) : null}
    </AppChrome>
  );
}
