import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { ApiError } from "../api/client";
import { todayWIB } from "../api/dailyReport";
import { pmsDeptLabel } from "../api/pms";
import { fetchVesselPMSTracking } from "../api/pmsAdmin";
import { fetchVessels } from "../api/vessels";
import { AdminPageHeader } from "../components/AdminPageHeader";
import { AdminShell } from "../components/AdminShell";
import { TrackingFilters, type DeptFilter } from "../components/pms/TrackingFilters";
import { TrackingMatrix, TrackingMatrixSkeleton } from "../components/pms/TrackingMatrix";
import { TrackingSummary } from "../components/pms/TrackingSummary";
import { TrackingToolbar } from "../components/pms/TrackingToolbar";
import { useRequireAdmin } from "../hooks/useRequireAdmin";
import { pmsCompliancePercent } from "../lib/pms";
import { daysInRange, monthStart, validateRange, type DateRange } from "../lib/pmsRange";
import { buildGroups } from "../lib/pmsTracking";

function parseDept(value: string | null): DeptFilter {
  return value === "engine" || value === "deck" ? value : "all";
}

/**
 * Semua filter disimpan di URL (?dept=&vessel=&from=&to=&cat=), jadi tautan bisa dibagikan
 * dan tombol kembali browser memulihkan pilihan.
 */
export function AdminPMSTrackingPage() {
  const { me, isAdmin, onLogout } = useRequireAdmin();
  const [params, setParams] = useSearchParams();
  const today = useMemo(() => todayWIB(), []);

  const vessels = useQuery({ queryKey: ["vessels"], queryFn: fetchVessels, enabled: isAdmin });
  const vesselList = useMemo(() => vessels.data?.items ?? [], [vessels.data]);

  const dept = parseDept(params.get("dept"));
  const vesselId = params.get("vessel") || vesselList[0]?.id || "";
  const range: DateRange = {
    from: params.get("from") ?? monthStart(today),
    to: params.get("to") ?? today,
  };
  const categoryParam = params.get("cat") ?? "all";
  const rangeError = validateRange(range);
  const rangeDays = daysInRange(range);

  function patch(next: Record<string, string | null>) {
    setParams(
      (prev) => {
        const q = new URLSearchParams(prev);
        for (const [k, v] of Object.entries(next)) {
          if (v === null || v === "") q.delete(k);
          else q.set(k, v);
        }
        return q;
      },
      { replace: true },
    );
  }

  const tracking = useQuery({
    queryKey: ["admin-pms-tracking", vesselId, range.from, range.to, dept],
    queryFn: () => fetchVesselPMSTracking(vesselId, range.from, range.to, dept),
    enabled: isAdmin && !!vesselId && !rangeError,
    retry: false,
  });

  const items = useMemo(() => tracking.data?.items ?? [], [tracking.data]);
  const groups = useMemo(() => buildGroups(items, range.from, range.to), [items, range.from, range.to]);
  const overall = useMemo(
    () => pmsCompliancePercent(items, range.from, range.to),
    [items, range.from, range.to],
  );
  const doneCount = useMemo(() => items.filter((i) => i.done_in_range).length, [items]);

  const categories = useMemo(
    () =>
      groups.map((g) => ({
        value: g.key,
        label: dept === "all" ? `${pmsDeptLabel(g.department)} · ${g.groupLabel}` : g.groupLabel,
      })),
    [groups, dept],
  );
  const category = categories.some((c) => c.value === categoryParam) ? categoryParam : "all";
  const shownGroups = useMemo(
    () => (category === "all" ? groups : groups.filter((g) => g.key === category)),
    [groups, category],
  );

  const days = tracking.data?.column_days ?? [];
  const rhRows = tracking.data && dept !== "deck" ? (tracking.data.rh_rows ?? []) : [];
  const vesselName = vesselList.find((v) => v.id === vesselId)?.name ?? "Kapal";
  const resetCategory = { cat: null };

  if (!me) {
    return (
      <main className="container page">
        <div className="island">
          <p className="t-footnote t-secondary" role="status">
            Memuat…
          </p>
        </div>
      </main>
    );
  }
  if (!isAdmin) return null;

  return (
    <AdminShell me={me} onLogout={onLogout}>
      <AdminPageHeader
        eyebrow="Pantau PMS"
        title="Pelacakan matriks"
        description="Centang = selesai di hari itu; kotak putus-putus = perlu dicek (harian, jatuh tempo mingguan, atau setelah RH daily report)."
        actions={
          <Link to="/admin/pms" className="btn btn--tinted">
            Kembali ke Pantau PMS
          </Link>
        }
      />

      <TrackingFilters
        today={today}
        dept={dept}
        onDept={(d) => patch({ dept: d === "all" ? null : d, ...resetCategory })}
        vessels={vesselList}
        vesselId={vesselId}
        onVessel={(id) => patch({ vessel: id, ...resetCategory })}
        range={range}
        onRange={(r) => patch({ from: r.from, to: r.to, ...resetCategory })}
        rangeError={rangeError}
        dayCount={rangeDays}
      />

      {tracking.data && items.length > 0 ? (
        <TrackingSummary overall={overall} doneCount={doneCount} taskCount={items.length} groups={groups} />
      ) : null}

      <section className="pms-panel" aria-busy={tracking.isFetching}>
        <div className="pms-panel__head">
          <div>
            <p>Matriks harian</p>
            <h2>{vesselName}</h2>
          </div>
        </div>

        {vessels.isSuccess && vesselList.length === 0 ? (
          <Empty title="Belum ada kapal">Tambahkan kapal di menu Akun &amp; kapal.</Empty>
        ) : rangeError ? (
          <Empty title="Rentang tanggal belum valid">{rangeError}</Empty>
        ) : tracking.isError ? (
          <div className="admin-panel-empty" role="alert">
            <strong>Pelacakan PMS gagal dimuat</strong>
            <span>
              {tracking.error instanceof ApiError ? tracking.error.message : "Periksa koneksi lalu coba lagi."}
            </span>
            <div>
              <button type="button" className="btn btn--tinted" onClick={() => void tracking.refetch()}>
                Coba lagi
              </button>
            </div>
          </div>
        ) : tracking.isLoading ? (
          <TrackingMatrixSkeleton />
        ) : tracking.data && items.length === 0 ? (
          <Empty title="Belum ada pekerjaan PMS aktif">Periksa penugasan PMS kapal atau template master.</Empty>
        ) : tracking.data && shownGroups.length === 0 ? (
          <Empty title="Tidak ada pekerjaan untuk kategori ini">
            Pilih kategori lain atau tampilkan semua kategori.
          </Empty>
        ) : tracking.data ? (
          <>
            <TrackingToolbar
              categories={categories}
              category={category}
              onCategory={(v) => patch({ cat: v === "all" ? null : v })}
              showRh={rhRows.length > 0}
            />
            <TrackingMatrix days={days} groups={shownGroups} rhRows={rhRows} today={today} />
          </>
        ) : null}
      </section>
    </AdminShell>
  );
}

function Empty({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="admin-panel-empty">
      <strong>{title}</strong>
      <span>{children}</span>
    </div>
  );
}