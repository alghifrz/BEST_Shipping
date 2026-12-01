import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Fragment, useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { todayWIB } from "../api/dailyReport";
import { pmsDeptLabel } from "../api/pms";
import { fetchVesselPMSTracking } from "../api/pmsAdmin";
import { fetchVessels } from "../api/vessels";
import { AdminShell } from "../components/AdminShell";
import {
  formatPMSDate,
  formatPMSTrackingDayHeader,
  trackingIntervalLabel,
} from "../lib/pms";

type DeptFilter = "all" | "engine" | "deck";

function monthStartWIB(): string {
  const today = todayWIB();
  return `${today.slice(0, 7)}-01`;
}

function parseDeptParam(value: string | null): DeptFilter {
  if (value === "engine" || value === "deck") return value;
  return "all";
}

export function AdminPMSTrackingPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [searchParams] = useSearchParams();

  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: me.data?.role === "admin",
  });

  const vesselList = vessels.data?.items ?? [];

  const [dept, setDept] = useState<DeptFilter>(() => parseDeptParam(searchParams.get("dept")));
  const [vesselId, setVesselId] = useState(() => searchParams.get("vessel") ?? "");
  const [trackFrom, setTrackFrom] = useState(monthStartWIB);
  const [trackTo, setTrackTo] = useState(todayWIB);

  useEffect(() => {
    if (!vesselId && vesselList.length > 0) {
      setVesselId(vesselList[0].id);
    }
  }, [vesselList, vesselId]);

  const tracking = useQuery({
    queryKey: ["admin-pms-tracking", vesselId, trackFrom, trackTo, dept],
    queryFn: () => fetchVesselPMSTracking(vesselId, trackFrom, trackTo, dept),
    enabled: me.data?.role === "admin" && !!vesselId && !!trackFrom && !!trackTo,
    retry: false,
  });

  const trackingItems = useMemo(() => tracking.data?.items ?? [], [tracking.data]);

  const trackingDoneCount = useMemo(
    () => trackingItems.filter((i) => i.done_in_range).length,
    [trackingItems],
  );

  const trackingGroups = useMemo(() => {
    const groups: {
      key: string;
      department: string;
      groupLabel: string;
      items: typeof trackingItems;
    }[] = [];
    for (const row of trackingItems) {
      const key = `${row.department}|${row.vessel_equipment_id}`;
      const last = groups[groups.length - 1];
      if (!last || last.key !== key) {
        groups.push({
          key,
          department: row.department,
          groupLabel: row.group_label,
          items: [row],
        });
      } else {
        last.items.push(row);
      }
    }
    return groups;
  }, [trackingItems]);

  const vesselName = vesselList.find((v) => v.id === vesselId)?.name ?? "Kapal";

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/pms", { replace: true });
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
          <p className="t-footnote t-secondary">Memuat…</p>
        </div>
      </main>
    );
  }

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <header className="admin-dashboard-header">
        <div>
          <p>Pantau PMS</p>
          <h1>Pelacakan matriks</h1>
          <span>
            Centang hijau = PMS dilakukan pada hari itu; kotak kuning = seharusnya dilakukan. Geser ke samping untuk
            melihat tiap hari dalam rentang.
          </span>
          <p className="t-footnote">
            <Link to="/admin/pms">Kembali ke Pantau PMS</Link>
          </p>
        </div>
        {tracking.data ? (
          <span className="badge badge--success t-footnote">{trackingDoneCount} pekerjaan tercatat di rentang</span>
        ) : null}
      </header>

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
            <label className="field__label" htmlFor="pms-track-vessel">
              Kapal
            </label>
            <select
              id="pms-track-vessel"
              className="select"
              value={vesselId}
              onChange={(e) => setVesselId(e.target.value)}
            >
              {vesselList.length === 0 ? (
                <option value="">Belum ada kapal</option>
              ) : (
                vesselList.map((v) => (
                  <option key={v.id} value={v.id}>
                    {v.name}
                  </option>
                ))
              )}
            </select>
          </div>
          <div className="field">
            <label className="field__label" htmlFor="pms-track-from">
              Dari tanggal
            </label>
            <input
              id="pms-track-from"
              type="date"
              className="input"
              value={trackFrom}
              onChange={(e) => setTrackFrom(e.target.value)}
            />
          </div>
          <div className="field">
            <label className="field__label" htmlFor="pms-track-to">
              Sampai tanggal
            </label>
            <input
              id="pms-track-to"
              type="date"
              className="input"
              value={trackTo}
              onChange={(e) => setTrackTo(e.target.value)}
            />
          </div>
        </div>
      </section>

      <section className="admin-dashboard-panel stack admin-pms-matrix-panel">
        <div className="admin-panel-heading">
          <div>
            <p>Matriks harian</p>
            <h2>{vesselName}</h2>
          </div>
        </div>

        {!vesselId || vesselList.length === 0 ? (
          <div className="admin-panel-empty">
            <strong>Belum ada kapal</strong>
            <span>Tambahkan kapal di menu Akun & kapal.</span>
          </div>
        ) : null}

        {vesselId ? (
          <>
            {tracking.isLoading ? (
              <p className="t-footnote t-secondary" role="status">
                Memuat pelacakan…
              </p>
            ) : null}
            {tracking.isError ? (
              <p className="field__error" role="alert">
                {tracking.error instanceof ApiError
                  ? tracking.error.message
                  : "Gagal memuat pelacakan PMS."}
              </p>
            ) : null}

            {tracking.data && trackingItems.length === 0 ? (
              <div className="admin-panel-empty">
                <strong>Belum ada pekerjaan PMS aktif</strong>
                <span>Periksa penugasan PMS kapal atau template master.</span>
              </div>
            ) : null}

            {tracking.data && trackingItems.length > 0 ? (
              <>
                <div className="admin-pms-matrix-toolbar">
                  <div className="admin-pms-matrix-legend t-footnote t-secondary" role="note">
                    <span className="admin-pms-matrix-legend__item">
                      <span className="admin-pms-cell admin-pms-cell--done" aria-hidden="true">
                        ✓
                      </span>
                      Selesai di hari itu
                    </span>
                    <span className="admin-pms-matrix-legend__item">
                      <span className="admin-pms-cell admin-pms-cell--due" aria-hidden="true" />
                      Jatuh tempo
                    </span>
                  </div>
                  <p className="t-footnote t-muted admin-pms-matrix-scroll-hint">Geser tabel ke samping untuk hari lainnya.</p>
                </div>
                <div
                  className="admin-pms-matrix-scroll"
                  tabIndex={0}
                  role="region"
                  aria-label="Matriks pelacakan PMS, geser horizontal untuk melihat tanggal"
                >
                  <table className="table admin-pms-matrix">
                    <colgroup>
                      <col className="pms-matrix-col-1" />
                      <col className="pms-matrix-col-2" />
                      <col className="pms-matrix-col-3" />
                    </colgroup>
                    <thead>
                      <tr>
                        <th className="num pms-matrix-pin-1" scope="col">
                          No
                        </th>
                        <th className="pms-matrix-pin-2" scope="col">
                          Pekerjaan
                        </th>
                        <th className="pms-matrix-pin-3" scope="col">
                          Interval
                        </th>
                        {(tracking.data.column_days ?? []).map((day) => (
                          <th
                            key={day}
                            className="admin-pms-matrix-day"
                            scope="col"
                            title={formatPMSDate(day)}
                          >
                            {formatPMSTrackingDayHeader(day)}
                          </th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {(() => {
                        let rowNo = 0;
                        const dayCols = tracking.data.column_days ?? [];
                        return trackingGroups.map((group) => (
                          <Fragment key={group.key}>
                            <tr className="admin-pms-matrix-group">
                              <td colSpan={3} className="admin-pms-matrix-group-label pms-matrix-pin-merged" scope="rowgroup">
                                <div
                                  className="admin-pms-matrix-group-label__inner"
                                  title={`${pmsDeptLabel(group.department)} · ${group.groupLabel}`}
                                >
                                  <span className="admin-pms-matrix-group-dept">{pmsDeptLabel(group.department)}</span>
                                  <span className="admin-pms-matrix-group-name">{group.groupLabel}</span>
                                </div>
                              </td>
                              {dayCols.map((day) => (
                                <td key={day} className="admin-pms-matrix-day admin-pms-matrix-group__day" aria-hidden="true" />
                              ))}
                            </tr>
                            {group.items.map((row) => {
                              rowNo += 1;
                              return (
                                <tr
                                  key={`${row.vessel_equipment_id}-${row.task_template_id}`}
                                  className="admin-pms-matrix-data"
                                >
                                  <td className="num pms-matrix-pin-1">{rowNo}</td>
                                  <td className="pms-matrix-pin-2">
                                    <span className="admin-pms-matrix-task-title" title={row.title}>
                                      {row.title}
                                    </span>
                                  </td>
                                  <td className="pms-matrix-pin-3 admin-pms-matrix-interval">
                                    {trackingIntervalLabel(row)}
                                  </td>
                                  {(row.days ?? []).map((cell) => {
                                    const label = formatPMSDate(cell.date);
                                    const aria = cell.done
                                      ? `Selesai, ${label}`
                                      : cell.due
                                        ? `Jatuh tempo, ${label}`
                                        : `Tidak ada catatan, ${label}`;
                                    return (
                                      <td key={cell.date} className="admin-pms-matrix-day">
                                        <div className="admin-pms-matrix-day__inner">
                                          <span className="sr-only">{aria}</span>
                                          {cell.done ? (
                                            <span className="admin-pms-cell admin-pms-cell--done" aria-hidden="true">
                                              ✓
                                            </span>
                                          ) : cell.due ? (
                                            <span className="admin-pms-cell admin-pms-cell--due" aria-hidden="true" />
                                          ) : null}
                                        </div>
                                      </td>
                                    );
                                  })}
                                </tr>
                              );
                            })}
                          </Fragment>
                        ));
                      })()}
                    </tbody>
                  </table>
                </div>
              </>
            ) : null}
          </>
        ) : null}
      </section>
    </AdminShell>
  );
}