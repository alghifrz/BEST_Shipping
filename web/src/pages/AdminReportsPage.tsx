import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  adminReportsExportURL,
  fetchAdminReports,
  fetchMissingToday,
  OPS_LABELS,
  opsBadgeClass,
  todayWIB,
} from "../api/dailyReport";
import { fetchVessels } from "../api/vessels";
import { AdminShell } from "../components/AdminShell";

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

type Preset = "today" | "7d" | "30d" | "custom";

export function AdminReportsPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const today = todayWIB();

  const [preset, setPreset] = useState<Preset>("30d");
  const [from, setFrom] = useState(daysAgoWIB(30));
  const [to, setTo] = useState(today);
  const [vesselId, setVesselId] = useState("");
  const [ops, setOps] = useState("");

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
    queryKey: ["daily-reports", "admin", from, to, vesselId, ops],
    queryFn: () =>
      fetchAdminReports({
        from,
        to,
        vessel_id: vesselId || undefined,
        operational_status: ops || undefined,
      }),
    enabled: me.data?.role === "admin",
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") {
      navigate("/laporan", { replace: true });
    }
  }, [me.data, navigate]);

  function applyPreset(next: Preset) {
    setPreset(next);
    if (next === "today") {
      setFrom(today);
      setTo(today);
    } else if (next === "7d") {
      setFrom(daysAgoWIB(6));
      setTo(today);
    } else if (next === "30d") {
      setFrom(daysAgoWIB(30));
      setTo(today);
    }
  }

  const activeFilters = useMemo(() => {
    const bits: string[] = [];
    if (vesselId) {
      const name = vessels.data?.items.find((v) => v.id === vesselId)?.name;
      bits.push(name ?? "Kapal");
    }
    if (ops) bits.push(OPS_LABELS[ops] ?? ops);
    return bits;
  }, [vesselId, ops, vessels.data]);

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

  const missingCount = missing.data?.items.length ?? 0;

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <header className="admin-hero row row--between row--wrap">
        <div className="stack stack--sm">
          <h1 className="t-title-1">Laporan harian</h1>
          <p className="t-subhead t-secondary">
            {reports.data?.items.length ?? 0} hasil
            {activeFilters.length ? ` · filter: ${activeFilters.join(", ")}` : ""}
          </p>
        </div>
        <div className="row row--wrap">
          <a
            className="btn btn--plain"
            href={adminReportsExportURL({
              from,
              to,
              vessel_id: vesselId || undefined,
              operational_status: ops || undefined,
            })}
          >
            Export CSV
          </a>
        {missingCount > 0 ? (
          <button
            type="button"
            className="btn btn--tinted"
            onClick={() => {
              applyPreset("today");
              setVesselId("");
              setOps("");
            }}
          >
            {missingCount} kapal belum lapor hari ini
          </button>
        ) : (
          <span className="badge badge--success">Semua kapal sudah lapor hari ini</span>
        )}
        </div>
      </header>

      <section className="island admin-filters stack">
        <div className="admin-seg" role="group" aria-label="Rentang cepat">
          {(
            [
              ["today", "Hari ini"],
              ["7d", "7 hari"],
              ["30d", "30 hari"],
              ["custom", "Kustom"],
            ] as const
          ).map(([key, label]) => (
            <button
              key={key}
              type="button"
              className={`admin-seg__item${preset === key ? " admin-seg__item--active" : ""}`}
              onClick={() => applyPreset(key)}
            >
              {label}
            </button>
          ))}
        </div>

        <div className="toolbar">
          <div className="field">
            <label className="field__label" htmlFor="from">
              Dari
            </label>
            <input
              id="from"
              className="input"
              type="date"
              value={from}
              onChange={(e) => {
                setPreset("custom");
                setFrom(e.target.value);
              }}
            />
          </div>
          <div className="field">
            <label className="field__label" htmlFor="to">
              Sampai
            </label>
            <input
              id="to"
              className="input"
              type="date"
              value={to}
              onChange={(e) => {
                setPreset("custom");
                setTo(e.target.value);
              }}
            />
          </div>
          <div className="field">
            <label className="field__label" htmlFor="vessel">
              Kapal
            </label>
            <select id="vessel" className="select" value={vesselId} onChange={(e) => setVesselId(e.target.value)}>
              <option value="">Semua kapal</option>
              {(vessels.data?.items ?? []).map((v) => (
                <option key={v.id} value={v.id}>
                  {v.name}
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label className="field__label" htmlFor="ops">
              Status operasional
            </label>
            <select id="ops" className="select" value={ops} onChange={(e) => setOps(e.target.value)}>
              <option value="">Semua status</option>
              {Object.entries(OPS_LABELS).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </div>
        </div>

        {vesselId || ops || preset !== "30d" ? (
          <button
            type="button"
            className="btn btn--plain"
            onClick={() => {
              applyPreset("30d");
              setVesselId("");
              setOps("");
            }}
          >
            Reset filter
          </button>
        ) : null}

        {missingCount > 0 && preset === "today" ? (
          <div className="admin-missing">
            <p className="t-footnote t-secondary">Belum lapor hari ini</p>
            <div className="row row--wrap">
              {(missing.data?.items ?? []).map((v) => (
                <span key={v.id} className="chip-link chip-link--static">
                  {v.name}
                </span>
              ))}
            </div>
          </div>
        ) : null}
      </section>

      {reports.isLoading ? <p className="t-body t-secondary">Memuat…</p> : null}
      {reports.isError ? (
        <p className="field__error" role="alert">
          {reports.error instanceof ApiError ? reports.error.message : "Gagal memuat daftar."}
        </p>
      ) : null}

      {reports.data ? (
        <div className="table-wrap">
          <table className="table">
            <thead>
              <tr>
                <th>Tanggal</th>
                <th>Kapal</th>
                <th>Pemeriksa</th>
                <th>Status</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {reports.data.items.length === 0 ? (
                <tr>
                  <td colSpan={5}>
                    <div className="empty stack stack--sm">
                      <p className="empty__title">Tidak ada laporan</p>
                      <p className="t-body t-secondary">Coba ubah rentang tanggal atau hapus filter kapal/status.</p>
                    </div>
                  </td>
                </tr>
              ) : (
                reports.data.items.map((r) => (
                  <tr key={r.id}>
                    <td className="t-num">{r.report_date}</td>
                    <td className="t-headline">{r.vessel_name}</td>
                    <td>{r.inspector_name}</td>
                    <td>
                      <span className={opsBadgeClass(r.operational_status)}>
                        {OPS_LABELS[r.operational_status] ?? r.operational_status}
                      </span>
                    </td>
                    <td className="num">
                      <Link to={`/admin/laporan/${r.id}`} className="btn btn--plain">
                        Detail
                      </Link>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      ) : null}
    </AdminShell>
  );
}
