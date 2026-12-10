import { useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchDeckOverview,
  fetchEngineOverview,
  currentPeriodWIB,
  fetchPMSRecap,
  PMS_MONTH_SHORT,
  pmsDeptLabel,
  pmsPercentBadge,
} from "../api/pms";
import { fetchFleetMonthlySummary } from "../api/pmsAdmin";
import { fetchVessels } from "../api/vessels";
import { AdminPageHeader } from "../components/AdminPageHeader";
import { AdminShell } from "../components/AdminShell";
import {
  actionableTaskCount,
  pmsDueStatusBadge,
  pmsMonthlyPercentBadge,
  pmsTaskStats,
} from "../lib/pms";

type DeptFilter = "all" | "engine" | "deck";

type FleetRow = {
  vesselId: string;
  vesselName: string;
  engineSlots: number;
  deckCategories: number;
  engineStats: ReturnType<typeof pmsTaskStats>;
  deckStats: ReturnType<typeof pmsTaskStats>;
  engineLoading: boolean;
  deckLoading: boolean;
  engineError: boolean;
  deckError: boolean;
};

function currentYearWIB(): number {
  return Number(
    new Intl.DateTimeFormat("en-CA", {
      timeZone: "Asia/Jakarta",
      year: "numeric",
    }).format(new Date()),
  );
}

export function AdminPMSPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: me.data?.role === "admin",
  });

  const [year, setYear] = useState(currentYearWIB());
  const [summaryMonth, setSummaryMonth] = useState(() => Number(currentPeriodWIB().slice(5, 7)));
  const [dept, setDept] = useState<DeptFilter>("all");
  const [vesselId, setVesselId] = useState("");
  const vesselList = vessels.data?.items ?? [];
  const enabled = me.data?.role === "admin" && vesselList.length > 0;

  const engineQueries = useQueries({
    queries: vesselList.map((v) => ({
      queryKey: ["pms", "engine", v.id],
      queryFn: () => fetchEngineOverview(v.id),
      enabled,
    })),
  });

  const deckQueries = useQueries({
    queries: vesselList.map((v) => ({
      queryKey: ["pms", "deck", v.id],
      queryFn: () => fetchDeckOverview(v.id),
      enabled,
    })),
  });

  const recap = useQuery({
    queryKey: ["pms", "recap", year],
    queryFn: () => fetchPMSRecap(year),
    enabled: me.data?.role === "admin",
  });

  const fleetSummary = useQuery({
    queryKey: ["pms", "fleet-summary", year, summaryMonth],
    queryFn: () => fetchFleetMonthlySummary(year, summaryMonth),
    enabled: enabled,
  });

  const complianceByVessel = useMemo(() => {
    const map = new Map<
      string,
      { engine: { plan: number; done: number; percent: number }; deck: { plan: number; done: number; percent: number } }
    >();
    for (const item of fleetSummary.data?.items ?? []) {
      map.set(item.vessel_id, { engine: item.engine, deck: item.deck });
    }
    return map;
  }, [fleetSummary.data]);

  const trackingLink = useMemo(() => {
    const p = new URLSearchParams();
    if (vesselId) p.set("vessel", vesselId);
    if (dept !== "all") p.set("dept", dept);
    const q = p.toString();
    return q ? `/admin/pms/pelacakan?${q}` : "/admin/pms/pelacakan";
  }, [vesselId, dept]);

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/pms", { replace: true });
  }, [me.data, navigate]);

  const fleetRows = useMemo((): FleetRow[] => {
    return vesselList.map((v, i) => {
      const engine = engineQueries[i]?.data;
      const deck = deckQueries[i]?.data;
      const engineTasks = engine?.equipment.flatMap((eq) => eq.tasks) ?? [];
      const deckTasks = deck?.categories.flatMap((cat) => cat.tasks) ?? [];
      return {
        vesselId: v.id,
        vesselName: v.name,
        engineSlots: engine?.equipment.length ?? 0,
        deckCategories: deck?.categories.length ?? 0,
        engineStats: pmsTaskStats(engineTasks),
        deckStats: pmsTaskStats(deckTasks),
        engineLoading: engineQueries[i]?.isLoading ?? true,
        deckLoading: deckQueries[i]?.isLoading ?? true,
        engineError: engineQueries[i]?.isError ?? false,
        deckError: deckQueries[i]?.isError ?? false,
      };
    });
  }, [vesselList, engineQueries, deckQueries]);

  const filteredRows = useMemo(() => {
    if (!vesselId) return fleetRows;
    return fleetRows.filter((r) => r.vesselId === vesselId);
  }, [fleetRows, vesselId]);

  const fleetTotals = useMemo(() => {
    let enginePerlu = 0;
    let engineLewat = 0;
    let deckPerlu = 0;
    let deckLewat = 0;
    for (const row of fleetRows) {
      enginePerlu += row.engineStats.perlu;
      engineLewat += row.engineStats.lewat;
      deckPerlu += row.deckStats.perlu;
      deckLewat += row.deckStats.lewat;
    }
    return { enginePerlu, engineLewat, deckPerlu, deckLewat };
  }, [fleetRows]);

  const selectedRow = useMemo(
    () => (vesselId ? fleetRows.find((r) => r.vesselId === vesselId) : null),
    [fleetRows, vesselId],
  );

  const selectedEngine = useMemo(() => {
    if (!vesselId) return null;
    const idx = vesselList.findIndex((v) => v.id === vesselId);
    return engineQueries[idx]?.data ?? null;
  }, [vesselId, vesselList, engineQueries]);

  const selectedDeck = useMemo(() => {
    if (!vesselId) return null;
    const idx = vesselList.findIndex((v) => v.id === vesselId);
    return deckQueries[idx]?.data ?? null;
  }, [vesselId, vesselList, deckQueries]);

  const fleetLoading = enabled && (engineQueries.some((q) => q.isLoading) || deckQueries.some((q) => q.isLoading));
  const fleetError =
    enabled && (engineQueries.some((q) => q.isError) || deckQueries.some((q) => q.isError));

  const recapRows = useMemo(() => {
    const rows = recap.data?.rows ?? [];
    if (dept === "all") return rows;
    return rows.filter((r) => r.department === dept);
  }, [recap.data, dept]);

  const yearOptions = useMemo(() => {
    const y = currentYearWIB();
    return [y - 1, y, y + 1];
  }, []);

  const summaryMonthLabel = useMemo(() => {
    const name = PMS_MONTH_SHORT[summaryMonth - 1] ?? String(summaryMonth);
    return `${name} ${year}`;
  }, [summaryMonth, year]);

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

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <AdminPageHeader
        eyebrow="Monitoring"
        title="Pantau PMS"
        description={
          <>
            <span>
              Status jatuh tempo Engine dan Deck dihitung saat dibaca. Data per kapal mengikuti penugasan PMS aktif.
            </span>
            <p className="t-footnote">
              <Link to="/admin/pms-kapal">PMS kapal</Link> · <Link to="/admin/form-pms">Form PMS</Link>
            </p>
          </>
        }
        actions={
          <>
            <Link to={trackingLink} className="btn btn--tinted">
              Matriks pelacakan
            </Link>
            <span className="badge badge--warning">
              {fleetLoading ? "…" : fleetTotals.enginePerlu + fleetTotals.deckPerlu} perlu dicek
            </span>
            <span className="badge badge--danger">
              {fleetLoading ? "…" : fleetTotals.engineLewat + fleetTotals.deckLewat} lewat
            </span>
          </>
        }
      />

      <section className="kpi-strip kpi-strip--3">
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">Engine</p>
          <p className="t-large-title t-num">
            {fleetLoading ? "…" : fleetTotals.enginePerlu}
            <span className="t-title-3 t-secondary"> perlu</span>
          </p>
          <p className="t-footnote t-secondary">
            {fleetLoading ? "Memuat…" : `${fleetTotals.engineLewat} lewat jatuh tempo`}
          </p>
        </article>
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">Deck</p>
          <p className="t-large-title t-num">
            {fleetLoading ? "…" : fleetTotals.deckPerlu}
            <span className="t-title-3 t-secondary"> perlu</span>
          </p>
          <p className="t-footnote t-secondary">
            {fleetLoading ? "Memuat…" : `${fleetTotals.deckLewat} lewat jatuh tempo`}
          </p>
        </article>
        <article className="island kpi-strip__item">
          <p className="t-caption t-muted">Kapal</p>
          <p className="t-large-title t-num">{vesselList.length}</p>
          <p className="t-footnote t-secondary">aktif dipantau</p>
        </article>
      </section>

      <section className="island admin-filters stack">
        <div className="admin-seg" role="group" aria-label="Tampilan departemen">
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
        <div className="toolbar row--wrap">
          <div className="field admin-template-vessel">
            <label className="field__label" htmlFor="pms-monitor-vessel">
              Kapal
            </label>
            <select
              id="pms-monitor-vessel"
              className="select"
              value={vesselId}
              onChange={(e) => setVesselId(e.target.value)}
            >
              <option value="">Semua kapal</option>
              {vesselList.map((v) => (
                <option key={v.id} value={v.id}>
                  {v.name}
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label className="field__label" htmlFor="pms-summary-month">
              Bulan ringkasan
            </label>
            <select
              id="pms-summary-month"
              className="select"
              value={summaryMonth}
              onChange={(e) => setSummaryMonth(Number(e.target.value))}
            >
              {PMS_MONTH_SHORT.map((label, idx) => (
                <option key={label} value={idx + 1}>
                  {label}
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label className="field__label" htmlFor="pms-summary-year">
              Tahun
            </label>
            <select
              id="pms-summary-year"
              className="select"
              value={year}
              onChange={(e) => setYear(Number(e.target.value))}
            >
              {yearOptions.map((y) => (
                <option key={y} value={y}>
                  {y}
                </option>
              ))}
            </select>
          </div>
        </div>
        <p className="t-footnote t-secondary">
          Ringkasan kapal untuk {summaryMonthLabel}. Skor = kepatuhan bulan ({`selesai ÷ target × 100%`}, dari
          centangan PMS). Di bawah 80% ditandai merah. Perlu/lewat = status jatuh tempo saat ini. Buka{" "}
          <Link to={trackingLink}>matriks pelacakan</Link> untuk detail harian.
        </p>
      </section>

      {fleetLoading ? (
        <section className="admin-dashboard-loading" role="status">
          Memuat status PMS semua kapal…
        </section>
      ) : null}

      {fleetError ? (
        <p className="field__error" role="alert">
          Sebagian data PMS gagal dimuat. Muat ulang halaman atau periksa penugasan kapal.
        </p>
      ) : null}

      {!fleetLoading && vesselList.length === 0 ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-empty">
            <strong>Belum ada kapal aktif</strong>
            <span>Tambahkan kapal di menu Akun KKM.</span>
          </div>
        </section>
      ) : null}

      {!fleetLoading && filteredRows.length > 0 ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-heading">
            <div>
              <p>Ringkasan</p>
              <h2>{vesselId ? selectedRow?.vesselName : "Semua kapal"}</h2>
              <span className="t-footnote t-muted">{summaryMonthLabel}</span>
            </div>
          </div>

          <div className="table-wrap admin-template-table-wrap">
            <table className="table admin-template-table admin-pms-summary-table">
              <thead>
                <tr className="admin-pms-summary-head">
                  <th rowSpan={2} scope="col">
                    Kapal
                  </th>
                  {(dept === "all" || dept === "engine") && (
                    <th colSpan={4} scope="colgroup" className="admin-pms-summary-dept admin-pms-summary-dept--engine">
                      Engine
                    </th>
                  )}
                  {(dept === "all" || dept === "deck") && (
                    <th colSpan={4} scope="colgroup" className="admin-pms-summary-dept admin-pms-summary-dept--deck">
                      Deck
                    </th>
                  )}
                </tr>
                <tr className="admin-pms-summary-subhead">
                  {(dept === "all" || dept === "engine") && (
                    <>
                      <th className="num" scope="col" title="Slot peralatan aktif">
                        Slot
                      </th>
                      <th className="num" scope="col">
                        Perlu
                      </th>
                      <th className="num" scope="col">
                        Lewat
                      </th>
                      <th className="num" scope="col" title="Kepatuhan bulan (selesai ÷ target)">
                        Skor %
                      </th>
                    </>
                  )}
                  {(dept === "all" || dept === "deck") && (
                    <>
                      <th
                        className={`num${dept === "all" ? " admin-pms-summary-deck-start" : ""}`}
                        scope="col"
                        title="Kategori aktif"
                      >
                        Kategori
                      </th>
                      <th className="num" scope="col">
                        Perlu
                      </th>
                      <th className="num" scope="col">
                        Lewat
                      </th>
                      <th className="num" scope="col" title="Kepatuhan bulan (selesai ÷ target)">
                        Skor %
                      </th>
                    </>
                  )}
                </tr>
              </thead>
              <tbody>
                {filteredRows.map((row) => {
                  const err = row.engineError || row.deckError;
                  const compliance = complianceByVessel.get(row.vesselId);
                  const summaryBusy = fleetSummary.isLoading || fleetSummary.isFetching;
                  return (
                    <tr key={row.vesselId}>
                      <td>
                        <button
                          type="button"
                          className="btn btn--plain admin-table-vessel"
                          onClick={() => setVesselId(row.vesselId)}
                        >
                          {row.vesselName}
                        </button>
                      </td>
                      {(dept === "all" || dept === "engine") && (
                        <>
                          <td className="num">{row.engineLoading ? "…" : row.engineSlots}</td>
                          <td className="num">
                            {err ? "—" : (
                              <span className={row.engineStats.perlu > 0 ? "badge badge--warning" : "badge"}>
                                {row.engineStats.perlu}
                              </span>
                            )}
                          </td>
                          <td className="num">
                            {err ? "—" : (
                              <span className={row.engineStats.lewat > 0 ? "badge badge--danger" : "badge"}>
                                {row.engineStats.lewat}
                              </span>
                            )}
                          </td>
                          <td className="num">
                            {err || summaryBusy ? (
                              "…"
                            ) : compliance ? (
                              <span
                                className={pmsMonthlyPercentBadge(compliance.engine.percent)}
                                title={`${compliance.engine.done.toLocaleString("id-ID")} dari ${compliance.engine.plan.toLocaleString("id-ID")} target`}
                              >
                                {compliance.engine.percent}%
                              </span>
                            ) : (
                              "—"
                            )}
                          </td>
                        </>
                      )}
                      {(dept === "all" || dept === "deck") && (
                        <>
                          <td className={`num${dept === "all" ? " admin-pms-summary-deck-start" : ""}`}>
                            {row.deckLoading ? "…" : row.deckCategories}
                          </td>
                          <td className="num">
                            {err ? "—" : (
                              <span className={row.deckStats.perlu > 0 ? "badge badge--warning" : "badge"}>
                                {row.deckStats.perlu}
                              </span>
                            )}
                          </td>
                          <td className="num">
                            {err ? "—" : (
                              <span className={row.deckStats.lewat > 0 ? "badge badge--danger" : "badge"}>
                                {row.deckStats.lewat}
                              </span>
                            )}
                          </td>
                          <td className="num">
                            {err || summaryBusy ? (
                              "…"
                            ) : compliance ? (
                              <span
                                className={pmsMonthlyPercentBadge(compliance.deck.percent)}
                                title={`${compliance.deck.done.toLocaleString("id-ID")} dari ${compliance.deck.plan.toLocaleString("id-ID")} target`}
                              >
                                {compliance.deck.percent}%
                              </span>
                            ) : (
                              "—"
                            )}
                          </td>
                        </>
                      )}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </section>
      ) : null}

      {vesselId && selectedEngine && (dept === "all" || dept === "engine") ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-heading admin-panel-heading--action">
            <div>
              <p>Engine</p>
              <h2>{selectedEngine.vessel_name}</h2>
            </div>
            <span className="t-footnote t-muted">
              {actionableTaskCount(selectedEngine.equipment.flatMap((e) => e.tasks))} perlu dicek
            </span>
          </div>
          {selectedEngine.equipment.length === 0 ? (
            <div className="admin-panel-empty">
              <strong>Belum ada slot Engine</strong>
              <span>Inisialisasi lewat menu PMS per kapal.</span>
            </div>
          ) : (
            <div className="table-wrap admin-template-table-wrap">
              <table className="table admin-template-table">
                <thead>
                  <tr>
                    <th scope="col">Peralatan</th>
                    <th scope="col">Tipe</th>
                    <th className="num" scope="col">
                      Perlu
                    </th>
                    <th className="num" scope="col">
                      Lewat
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {selectedEngine.equipment.map((eq) => {
                    const stats = pmsTaskStats(eq.tasks);
                    return (
                      <tr key={eq.id}>
                        <td>{eq.label}</td>
                        <td>
                          <span className="t-footnote admin-template-code">{eq.type_code}</span>
                        </td>
                        <td className="num">
                          <span className={stats.perlu > 0 ? "badge badge--warning" : "badge"}>{stats.perlu}</span>
                        </td>
                        <td className="num">
                          <span className={stats.lewat > 0 ? "badge badge--danger" : "badge"}>{stats.lewat}</span>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </section>
      ) : null}

      {vesselId && selectedDeck && (dept === "all" || dept === "deck") ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-heading admin-panel-heading--action">
            <div>
              <p>Deck</p>
              <h2>{selectedDeck.vessel_name}</h2>
            </div>
            <span className="t-footnote t-muted">
              {actionableTaskCount(selectedDeck.categories.flatMap((c) => c.tasks))} perlu dicek
            </span>
          </div>
          {selectedDeck.categories.length === 0 ? (
            <div className="admin-panel-empty">
              <strong>Belum ada kategori Deck aktif</strong>
              <span>Aktifkan kategori di menu PMS per kapal.</span>
            </div>
          ) : (
            <div className="table-wrap admin-template-table-wrap">
              <table className="table admin-template-table">
                <thead>
                  <tr>
                    <th scope="col">Kategori</th>
                    <th className="num" scope="col">
                      Pekerjaan
                    </th>
                    <th className="num" scope="col">
                      Perlu
                    </th>
                    <th className="num" scope="col">
                      Lewat
                    </th>
                    <th scope="col">Contoh status</th>
                  </tr>
                </thead>
                <tbody>
                  {selectedDeck.categories.map((cat) => {
                    const stats = pmsTaskStats(cat.tasks);
                    const worst =
                      cat.tasks.find((t) => t.status === "LEWAT" || t.status === "RH_BELUM_ADA") ??
                      cat.tasks.find((t) => t.status !== "SELESAI");
                    return (
                      <tr key={cat.id}>
                        <td>{cat.label}</td>
                        <td className="num">{cat.tasks.length}</td>
                        <td className="num">
                          <span className={stats.perlu > 0 ? "badge badge--warning" : "badge"}>{stats.perlu}</span>
                        </td>
                        <td className="num">
                          <span className={stats.lewat > 0 ? "badge badge--danger" : "badge"}>{stats.lewat}</span>
                        </td>
                        <td>
                          {worst ? (
                            <span className={pmsDueStatusBadge(worst.status)}>{worst.status}</span>
                          ) : (
                            <span className="badge badge--success">SELESAI</span>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </section>
      ) : null}

      <details className="island admin-archive">
        <summary className="admin-archive__summary">
          <span className="t-headline">Arsip checklist bulanan (lama)</span>
          <span className="t-footnote t-secondary">
            Hanya riwayat; PMS baru memakai Engine/Deck per eksekusi harian.
          </span>
        </summary>

        <div className="stack stack--sm admin-archive__body">
          <div className="row row--between row--wrap">
            <div className="toolbar toolbar--inline">
              <label className="field">
                <span className="field__label">Tahun arsip</span>
                <select
                  className="select"
                  aria-label="Tahun rekapan arsip"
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
            </div>
            <a className="btn btn--plain" href={`/api/pms/recap/export?year=${year}`}>
              Export CSV
            </a>
          </div>

          {recap.isLoading ? <p className="t-footnote t-secondary">Memuat arsip…</p> : null}
          {recap.isError ? (
            <p className="field__error" role="alert">
              {recap.error instanceof ApiError ? recap.error.message : "Gagal memuat arsip."}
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
                  {recapRows.length === 0 ? (
                    <tr>
                      <td colSpan={13}>
                        <p className="t-footnote t-secondary">Tidak ada data arsip untuk filter ini.</p>
                      </td>
                    </tr>
                  ) : (
                    recapRows.map((row) => (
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
                                title="Detail checklist lama"
                              >
                                <span className="pms-recap__ratio t-num">
                                  {cell.actual}/{cell.plan}
                                </span>
                                <span className={`badge ${pmsPercentBadge(cell.percent)}`}>{cell.percent}%</span>
                              </Link>
                            ) : (
                              <span className="t-muted">-</span>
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
        </div>
      </details>
    </AdminShell>
  );
}