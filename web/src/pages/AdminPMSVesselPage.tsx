import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchVesselPMSAssignment,
  seedVesselEngineSlots,
  setVesselDeckCategory,
  setVesselEngineCategory,
  setVesselEngineSlot,
} from "../api/pmsAdmin";
import { fetchVessels } from "../api/vessels";
import { AdminShell } from "../components/AdminShell";

type Department = "engine" | "deck";

export function AdminPMSVesselPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: me.data?.role === "admin",
  });

  const [vesselId, setVesselId] = useState("");
  const [department, setDepartment] = useState<Department>("deck");
  const [ae3Active, setAe3Active] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  const assignment = useQuery({
    queryKey: ["admin-pms-vessel", vesselId, department],
    queryFn: () => fetchVesselPMSAssignment(vesselId, department),
    enabled: me.data?.role === "admin" && !!vesselId,
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data && me.data.role !== "admin") {
      navigate("/", { replace: true });
    }
  }, [me.data, navigate]);

  useEffect(() => {
    const list = vessels.data?.items ?? [];
    if (!vesselId && list.length > 0) {
      setVesselId(list[0].id);
    }
  }, [vessels.data, vesselId]);

  const vesselName = vessels.data?.items.find((v) => v.id === vesselId)?.name ?? "";

  const toggleDeck = useMutation({
    mutationFn: ({ equipmentTypeId, enabled }: { equipmentTypeId: string; enabled: boolean }) =>
      setVesselDeckCategory(vesselId, equipmentTypeId, enabled),
    onSuccess: (data) => {
      queryClient.setQueryData(["admin-pms-vessel", vesselId, department], data);
      setFormError(null);
    },
    onError: (err: unknown) => {
      setFormError(err instanceof ApiError ? err.message : "Gagal menyimpan penugasan Deck");
    },
  });

  const toggleEngine = useMutation({
    mutationFn: (input: {
      vesselEquipmentId?: string;
      equipmentTypeId?: string;
      enabled: boolean;
    }) => {
      if (input.vesselEquipmentId) {
        return setVesselEngineSlot(input.vesselEquipmentId, input.enabled);
      }
      if (input.equipmentTypeId) {
        return setVesselEngineCategory(vesselId, input.equipmentTypeId, input.enabled);
      }
      return Promise.reject(new Error("Penugasan Engine tidak valid"));
    },
    onSuccess: (data) => {
      queryClient.setQueryData(["admin-pms-vessel", vesselId, department], data);
      setFormError(null);
    },
    onError: (err: unknown) => {
      setFormError(err instanceof ApiError ? err.message : "Gagal menyimpan penugasan Engine");
    },
  });

  const seedEngine = useMutation({
    mutationFn: () => seedVesselEngineSlots(vesselId, ae3Active),
    onSuccess: (data) => {
      queryClient.setQueryData(["admin-pms-vessel", vesselId, department], data);
      setFormError(null);
    },
    onError: (err: unknown) => {
      setFormError(err instanceof ApiError ? err.message : "Gagal menginisialisasi slot Engine");
    },
  });

  const deckItems = assignment.data?.deck_items ?? [];
  const engineItems = assignment.data?.engine_items ?? [];
  const engineSeeded = assignment.data?.engine_seeded ?? false;

  const enabledDeckCount = useMemo(() => deckItems.filter((d) => d.enabled).length, [deckItems]);
  const enabledEngineCount = useMemo(() => engineItems.filter((d) => d.enabled).length, [engineItems]);

  const ready = !!vesselId && !assignment.isLoading && !assignment.isError && !!assignment.data;

  async function onLogout() {
    await logout();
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

  const busy = toggleDeck.isPending || toggleEngine.isPending || seedEngine.isPending;

  const legend =
    ready && department === "deck" ? (
      <>
        <span className="badge badge--info">{enabledDeckCount} aktif</span>
        <span className="badge">{deckItems.length} kategori</span>
      </>
    ) : ready && department === "engine" && engineSeeded ? (
      <>
        <span className="badge badge--info">{enabledEngineCount} aktif</span>
        <span className="badge">{engineItems.length} slot</span>
      </>
    ) : null;

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <header className="admin-dashboard-header">
        <div>
          <p>Penugasan</p>
          <h1>PMS per kapal</h1>
          <span>
            Pilih kategori Deck atau slot Engine yang aktif untuk kapal tertentu. KKM hanya melihat yang diaktifkan.
          </span>
          <p className="t-footnote">
            <Link to="/admin/form-pms">Master template PMS</Link> — kelola daftar pekerjaan global Engine dan Deck.
          </p>
        </div>
        {legend ? <div className="row row--wrap admin-legend">{legend}</div> : null}
      </header>

      {formError ? (
        <p className="field__error" role="alert">
          {formError}
        </p>
      ) : null}

      <section className="island admin-filters stack">
        <div className="admin-seg" role="group" aria-label="Departemen PMS">
          {(
            [
              ["deck", "Deck"],
              ["engine", "Engine"],
            ] as const
          ).map(([key, label]) => (
            <button
              key={key}
              type="button"
              className={`admin-seg__item${department === key ? " admin-seg__item--active" : ""}`}
              onClick={() => setDepartment(key)}
            >
              {label}
            </button>
          ))}
        </div>
        <div className="toolbar">
          <div className="field admin-template-vessel">
            <label className="field__label" htmlFor="pms-vessel">
              Kapal
            </label>
            <select
              id="pms-vessel"
              className="select"
              value={vesselId}
              onChange={(e) => setVesselId(e.target.value)}
            >
              <option value="">— Pilih kapal —</option>
              {(vessels.data?.items ?? []).map((v) => (
                <option key={v.id} value={v.id}>
                  {v.name}
                </option>
              ))}
            </select>
          </div>
        </div>
        <p className="t-footnote t-secondary">
          {department === "deck"
            ? "Centang kategori Deck yang berlaku untuk kapal ini. Nonaktif = tidak muncul di aplikasi KKM."
            : "Aktifkan slot Engine yang terpasang di kapal. Kategori baru dari Form PMS muncul di daftar (belum centang) setelah slot standar diinisialisasi."}
        </p>
      </section>

      {!vesselId ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-empty">
            <strong>Pilih kapal</strong>
            <span>Gunakan filter di atas untuk mulai mengatur penugasan PMS.</span>
          </div>
        </section>
      ) : null}

      {vesselId && assignment.isLoading ? (
        <section className="admin-dashboard-loading" role="status">
          Memuat penugasan PMS…
        </section>
      ) : null}

      {vesselId && assignment.isError ? (
        <p className="field__error" role="alert">
          {assignment.error instanceof ApiError
            ? assignment.error.message
            : "Gagal memuat penugasan untuk kapal ini."}
        </p>
      ) : null}

      {ready && department === "deck" && deckItems.length === 0 ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-empty">
            <strong>Belum ada kategori Deck</strong>
            <span>Tambahkan kategori di Form PMS atau jalankan impor Deck di server.</span>
          </div>
          <Link to="/admin/form-pms" className="btn btn--tinted">
            Buka Form PMS
          </Link>
        </section>
      ) : null}

      {ready && department === "deck" && deckItems.length > 0 ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-heading">
            <div>
              <p>Deck</p>
              <h2>{vesselName || assignment.data?.vessel_name}</h2>
            </div>
            <span className="t-footnote t-muted">
              {enabledDeckCount} dari {deckItems.length} kategori aktif
            </span>
          </div>

          <div className="table-wrap admin-template-table-wrap">
            <table className="table admin-template-table">
              <thead>
                <tr>
                  <th className="num" scope="col">
                    No
                  </th>
                  <th scope="col">Kategori</th>
                  <th scope="col">Kode</th>
                  <th scope="col">Status</th>
                </tr>
              </thead>
              <tbody>
                {deckItems.map((row, index) => (
                  <tr key={row.equipment_type_id}>
                    <td className="num">{index + 1}</td>
                    <td>{row.equipment_type_name}</td>
                    <td>
                      <span className="t-subhead admin-template-code">{row.equipment_type_code}</span>
                    </td>
                    <td>
                      <label className="admin-template-active check">
                        <input
                          type="checkbox"
                          checked={row.enabled}
                          disabled={busy}
                          onChange={(e) =>
                            toggleDeck.mutate({
                              equipmentTypeId: row.equipment_type_id,
                              enabled: e.target.checked,
                            })
                          }
                        />
                        <span>{row.enabled ? "Aktif" : "Nonaktif"}</span>
                      </label>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      ) : null}

      {ready && department === "engine" && !engineSeeded ? (
        <section className="admin-dashboard-panel stack">
          <div className="admin-panel-heading">
            <div>
              <p>Engine</p>
              <h2>{vesselName || assignment.data?.vessel_name}</h2>
            </div>
          </div>
          <div className="admin-panel-empty">
            <strong>Slot Engine belum diinisialisasi</strong>
            <span>
              Buat daftar slot standar (seperti seed demo), lalu aktifkan per slot sesuai peralatan di kapal.
            </span>
          </div>
          <label className="admin-template-active check">
            <input type="checkbox" checked={ae3Active} onChange={(e) => setAe3Active(e.target.checked)} />
            <span>Sertakan AE #3 (opsional)</span>
          </label>
          <div>
            <button
              type="button"
              className="btn btn--tinted"
              disabled={seedEngine.isPending}
              onClick={() => seedEngine.mutate()}
            >
              Inisialisasi slot Engine
            </button>
          </div>
        </section>
      ) : null}

      {ready && department === "engine" && engineSeeded ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-heading">
            <div>
              <p>Engine</p>
              <h2>{vesselName || assignment.data?.vessel_name}</h2>
            </div>
            <span className="t-footnote t-muted">
              {enabledEngineCount} dari {engineItems.length} slot aktif
            </span>
          </div>

          <div className="table-wrap admin-template-table-wrap">
            <table className="table admin-template-table">
              <thead>
                <tr>
                  <th className="num" scope="col">
                    No
                  </th>
                  <th scope="col">Label / slot</th>
                  <th scope="col">Tipe</th>
                  <th scope="col">Status</th>
                </tr>
              </thead>
              <tbody>
                {engineItems.map((row, index) => (
                  <tr key={row.vessel_equipment_id ?? row.equipment_type_id}>
                    <td className="num">{index + 1}</td>
                    <td>{row.vessel_label}</td>
                    <td>
                      <span className="t-subhead">{row.equipment_type_name}</span>
                    </td>
                    <td>
                      <label className="admin-template-active check">
                        <input
                          type="checkbox"
                          checked={row.enabled}
                          disabled={busy}
                          onChange={(e) =>
                            toggleEngine.mutate(
                              row.vessel_equipment_id
                                ? {
                                    vesselEquipmentId: row.vessel_equipment_id,
                                    enabled: e.target.checked,
                                  }
                                : {
                                    equipmentTypeId: row.equipment_type_id,
                                    enabled: e.target.checked,
                                  },
                            )
                          }
                        />
                        <span>{row.enabled ? "Aktif" : "Nonaktif"}</span>
                      </label>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      ) : null}
    </AdminShell>
  );
}