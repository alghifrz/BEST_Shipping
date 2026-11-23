import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  currentPeriodWIB,
  currentYearWIB,
  fetchAdminPMS,
  fetchPMSRecap,
  generatePMS,
  PMS_MONTH_SHORT,
  pmsDeptLabel,
  pmsPercentBadge,
  PMS_STATUS_LABELS,
  pmsStatusBadge,
} from "../api/pms";
import { AdminShell } from "../components/AdminShell";

type DeptFilter = "all" | "engine" | "deck";

export function AdminPMSPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const [year, setYear] = useState(currentYearWIB());
  const [genPeriod, setGenPeriod] = useState(currentPeriodWIB());
  const [dept, setDept] = useState<DeptFilter>("all");
  const period = currentPeriodWIB();

  const recap = useQuery({
    queryKey: ["pms", "recap", year],
    queryFn: () => fetchPMSRecap(year),
    enabled: me.data?.role === "admin",
  });
  const current = useQuery({
    queryKey: ["pms", "admin", period],
    queryFn: () => fetchAdminPMS(period),
    enabled: me.data?.role === "admin",
  });

  const yearOptions = useMemo(() => {
    const y = currentYearWIB();
    return [y - 1, y, y + 1];
  }, []);

  const filteredRows = useMemo(() => {
    const rows = recap.data?.rows ?? [];
    if (dept === "all") return rows;
    return rows.filter((r) => r.department === dept);
  }, [recap.data, dept]);

  const monthSummary = useMemo(() => {
    const items = current.data?.items ?? [];
    const total = items.length;
    const done = items.filter((c) => c.status === "submitted").length;
    const byDept = {
      engine: items.filter((c) => c.department === "engine"),
      deck: items.filter((c) => c.department === "deck"),
    };
    return { total, done, byDept };
  }, [current.data]);

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/pms", { replace: true });
  }, [me.data, navigate]);

  const gen = useMutation({
    mutationFn: () => generatePMS(genPeriod),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["pms"] });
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

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <header className="admin-hero row row--between row--wrap">
        <div className="stack stack--sm">
          <h1 className="t-title-1">Rekapan PMS</h1>
          <p className="t-subhead t-secondary">Engine & Deck per kapal · Tahun {year}</p>
        </div>
        <a className="btn btn--plain" href={`/api/pms/recap/export?year=${year}`}>
          Export CSV
        </a>
      </header>

      <section className="kpi-strip kpi-strip--3">
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">Periode {period}</p>
          <p className="t-large-title t-num">
            {monthSummary.done}
            <span className="t-title-3 t-secondary">/{monthSummary.total}</span>
          </p>
          <p className="t-footnote t-secondary">checklist selesai</p>
        </article>
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">Engine</p>
          <p className="t-large-title t-num">
            {monthSummary.byDept.engine.filter((c) => c.status === "submitted").length}
            <span className="t-title-3 t-secondary">/{monthSummary.byDept.engine.length}</span>
          </p>
          <p className="t-footnote t-secondary">selesai bulan ini</p>
        </article>
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">Deck</p>
          <p className="t-large-title t-num">
            {monthSummary.byDept.deck.filter((c) => c.status === "submitted").length}
            <span className="t-title-3 t-secondary">/{monthSummary.byDept.deck.length}</span>
          </p>
          <p className="t-footnote t-secondary">selesai bulan ini</p>
        </article>
      </section>

      <section className="island stack">
        <div className="row row--between row--wrap">
          <div>
            <h2 className="t-headline">Checklist bulan ini · {period}</h2>
            <p className="t-footnote t-muted">Klik baris untuk melihat isi pekerjaan, tanggal, dan catatan KKM.</p>
          </div>
        </div>
        {current.isLoading ? <p className="t-body t-secondary">Memuat daftar…</p> : null}
        {current.isError ? (
          <p className="field__error" role="alert">
            {current.error instanceof ApiError ? current.error.message : "Gagal memuat checklist."}
          </p>
        ) : null}
        {(current.data?.items ?? []).length === 0 && !current.isLoading ? (
          <div className="empty stack stack--sm">
            <p className="empty__title">Belum ada checklist</p>
            <p className="t-body t-secondary">Generate bulan di bawah untuk membuat Engine & Deck per kapal.</p>
          </div>
        ) : (
          <div className="list">
            {(current.data?.items ?? [])
              .filter((c) => dept === "all" || c.department === dept)
              .map((c) => {
                const done = c.done_count ?? 0;
                const total = c.item_count ?? 0;
                const pct = total > 0 ? Math.round((done / total) * 100) : 0;
                return (
                  <Link key={c.id} to={`/admin/pms/${c.id}`} className="list__row">
                    <div className="stack stack--sm" style={{ flex: 1, minWidth: 0 }}>
                      <span className="list__title">{c.vessel_name}</span>
                      <span className="t-footnote t-secondary">
                        {pmsDeptLabel(c.department)} · {done}/{total} item · {pct}%
                      </span>
                    </div>
                    <span className={pmsStatusBadge(c.status)}>{PMS_STATUS_LABELS[c.status] ?? c.status}</span>
                  </Link>
                );
              })}
          </div>
        )}
      </section>

      <section className="island admin-filters stack">
        <div className="row row--between row--wrap">
          <div className="admin-seg" role="group" aria-label="Filter departemen">
            {(
              [
                ["all", "Semua"],
                ["engine", "Engine"],
                ["deck", "Deck"],
              ] as const
            ).map(([key, label]) => (
              <button
                key={key}
                type="button"
                className={`admin-seg__item${dept === key ? " admin-seg__item--active" : ""}`}
                onClick={() => setDept(key)}
              >
                {label}
              </button>
            ))}
          </div>
          <div className="toolbar toolbar--inline">
            <label className="t-footnote t-secondary">
              Tahun{" "}
              <select
                className="input"
                aria-label="Tahun rekapan"
                value={year}
                onChange={(e) => setYear(Number(e.target.value))}
              >
                {yearOptions.map((y) => (
                  <option key={y} value={y}>
                    {y}
                  </option>
                ))}
              </select>
            </label>
            <input
              className="input"
              type="month"
              aria-label="Periode generate"
              value={genPeriod}
              onChange={(e) => setGenPeriod(e.target.value)}
            />
            <button type="button" className="btn btn--tinted" disabled={gen.isPending} onClick={() => gen.mutate()}>
              {gen.isPending ? "…" : "Generate bulan"}
            </button>
          </div>
        </div>

        <div className="row row--wrap admin-legend">
          <span className="t-caption t-muted">Warna %:</span>
          <span className="badge badge--success">≥90%</span>
          <span className="badge badge--warning">80–89%</span>
          <span className="badge badge--danger">&lt;80%</span>
        </div>

        {gen.isSuccess ? (
          <p className="t-footnote t-secondary" role="status">
            {gen.data.checklists_upsert} checklist baru · {gen.data.notifications} notifikasi · {gen.data.period}
          </p>
        ) : null}
        {gen.isError ? (
          <p className="field__error" role="alert">
            {gen.error instanceof ApiError ? gen.error.message : "Gagal generate."}
          </p>
        ) : null}
      </section>

      {recap.isLoading ? <p className="t-body t-secondary">Memuat rekapan…</p> : null}
      {recap.isError ? (
        <p className="field__error" role="alert">
          {recap.error instanceof ApiError ? recap.error.message : "Gagal memuat rekapan."}
        </p>
      ) : null}

      {recap.data ? (
        <div className="table-wrap">
          <table className="table pms-recap">
            <thead>
              <tr>
                <th className="pms-recap__sticky">Kapal</th>
                {PMS_MONTH_SHORT.map((m) => (
                  <th key={m}>{m}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {filteredRows.length === 0 ? (
                <tr>
                  <td colSpan={13}>
                    <div className="empty stack stack--sm">
                      <p className="empty__title">Tidak ada baris</p>
                      <p className="t-body t-secondary">
                        {dept === "all"
                          ? "Belum ada kapal aktif atau generate checklist dulu."
                          : `Tidak ada baris ${pmsDeptLabel(dept)} untuk tahun ini.`}
                      </p>
                    </div>
                  </td>
                </tr>
              ) : (
                filteredRows.map((row) => (
                  <tr key={`${row.vessel_id}-${row.department}`}>
                    <td className="pms-recap__sticky pms-recap__name">
                      <span className="pms-recap__vessel">{row.vessel_name}</span>
                      <span className={`badge ${row.department === "engine" ? "badge--info" : "badge--warning"}`}>
                        {pmsDeptLabel(row.department)}
                      </span>
                    </td>
                    {row.months.map((cell, mi) => (
                      <td key={`${row.vessel_id}-${row.department}-${mi}`} className="pms-recap__cell">
                        {cell ? (
                          <Link
                            to={`/admin/pms/${cell.checklist_id}`}
                            className="pms-recap__chip"
                            title="Lihat detail checklist"
                          >
                            <span className="pms-recap__ratio t-num">
                              {cell.actual}/{cell.plan}
                            </span>
                            <span className={`badge ${pmsPercentBadge(cell.percent)}`}>{cell.percent}%</span>
                          </Link>
                        ) : (
                          <span className="t-muted">—</span>
                        )}
                      </td>
                    ))}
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
