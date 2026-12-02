import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchAdminVesselChecklist,
  saveAdminVesselChecklist,
  type VesselChecklistItem,
} from "../api/vesselChecklist";
import {
  fetchAdminVesselRHFields,
  saveAdminVesselRHFields,
  type VesselRHField,
} from "../api/vesselRh";
import { fetchVessels } from "../api/vessels";
import { AdminItemActionButtons } from "../components/AdminItemActions";
import { AdminShell } from "../components/AdminShell";

type DraftItem = VesselChecklistItem & { key: string };
type RhDraftItem = VesselRHField & { key: string };

function toDraft(items: VesselChecklistItem[]): DraftItem[] {
  return items.map((it, i) => ({
    ...it,
    key: `${it.code || "new"}-${i}`,
  }));
}

function toRhDraft(items: VesselRHField[]): RhDraftItem[] {
  return items.map((it) => ({
    ...it,
    key: it.field_key,
  }));
}

function slugHint(label: string): string {
  return label
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_|_$/g, "")
    .slice(0, 64);
}


function ChecklistItemFields({
  item,
  idSuffix,
  onLabel,
  onCode,
  onActive,
}: {
  item: DraftItem;
  idSuffix: string;
  onLabel: (value: string) => void;
  onCode: (value: string) => void;
  onActive: (value: boolean) => void;
}) {
  const labelId = `label-${item.key}${idSuffix}`;
  const codeId = `code-${item.key}${idSuffix}`;
  return (
    <>
      <div className="field">
        <label className="field__label" htmlFor={labelId}>
          Label (tampil di KKM)
        </label>
        <input
          id={labelId}
          className="input"
          value={item.label}
          onChange={(e) => onLabel(e.target.value)}
        />
      </div>
      <div className="field">
        <label className="field__label" htmlFor={codeId}>
          Kode
        </label>
        <input
          id={codeId}
          className="input"
          value={item.code}
          placeholder={slugHint(item.label) || "otomatis dari label"}
          onChange={(e) => onCode(e.target.value)}
        />
      </div>
      <label className="admin-template-active check">
        <input type="checkbox" checked={item.is_active} onChange={(e) => onActive(e.target.checked)} />
        <span>Aktif di form KKM</span>
      </label>
    </>
  );
}

export function AdminDailyChecklistPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: me.data?.role === "admin",
  });

  const [vesselId, setVesselId] = useState("");
  const [draft, setDraft] = useState<DraftItem[]>([]);
  const [formError, setFormError] = useState<string | null>(null);
  const [okMsg, setOkMsg] = useState<string | null>(null);
  const [editingKey, setEditingKey] = useState<string | null>(null);
  const [rhDraft, setRhDraft] = useState<RhDraftItem[]>([]);
  const [editingRhKey, setEditingRhKey] = useState<string | null>(null);
  const editDialogRef = useRef<HTMLDialogElement>(null);
  const editRhDialogRef = useRef<HTMLDialogElement>(null);

  const checklist = useQuery({
    queryKey: ["admin-daily-checklist", vesselId],
    queryFn: () => fetchAdminVesselChecklist(vesselId),
    enabled: me.data?.role === "admin" && !!vesselId,
  });

  const rhFields = useQuery({
    queryKey: ["admin-daily-rh", vesselId],
    queryFn: () => fetchAdminVesselRHFields(vesselId),
    enabled: me.data?.role === "admin" && !!vesselId,
  });

  const editingItem = useMemo(
    () => (editingKey ? (draft.find((d) => d.key === editingKey) ?? null) : null),
    [draft, editingKey],
  );
  const editingRhItem = useMemo(
    () => (editingRhKey ? (rhDraft.find((d) => d.key === editingRhKey) ?? null) : null),
    [rhDraft, editingRhKey],
  );

  useEffect(() => {
    if (editingKey && editingItem) {
      if (!editDialogRef.current?.open) editDialogRef.current?.showModal();
    } else {
      editDialogRef.current?.close();
    }
  }, [editingKey, editingItem]);

  useEffect(() => {
    if (editingRhKey && editingRhItem) {
      if (!editRhDialogRef.current?.open) editRhDialogRef.current?.showModal();
    } else {
      editRhDialogRef.current?.close();
    }
  }, [editingRhKey, editingRhItem]);

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/laporan", { replace: true });
  }, [me.data, navigate]);

  useEffect(() => {
    const list = vessels.data?.items ?? [];
    if (!list.length) return;
    if (!vesselId || !list.some((v) => v.id === vesselId)) {
      setVesselId(list[0].id);
    }
  }, [vessels.data, vesselId]);

  useEffect(() => {
    if (!checklist.data) return;
    setDraft(toDraft(checklist.data.items));
    setFormError(null);
    setOkMsg(null);
    setEditingKey(null);
  }, [checklist.data]);

  useEffect(() => {
    if (!rhFields.data) return;
    setRhDraft(toRhDraft(rhFields.data.items));
    setEditingRhKey(null);
  }, [rhFields.data]);

  const mutation = useMutation({
    mutationFn: async () => {
      const checklistBody = draft.map((d, i) => ({
        code: d.code.trim() || slugHint(d.label),
        label: d.label.trim(),
        order: i + 1,
        is_active: d.is_active,
      }));
      const rhBody = rhDraft.map((d, i) => ({
        field_key: d.field_key,
        label: d.label.trim(),
        order: i + 1,
        is_active: d.is_active,
      }));
      const [clRes, rhRes] = await Promise.all([
        saveAdminVesselChecklist(vesselId, checklistBody),
        saveAdminVesselRHFields(vesselId, rhBody),
      ]);
      return { checklist: clRes, rh: rhRes };
    },
    onSuccess: async (res) => {
      setOkMsg("Form harian kapal disimpan.");
      setFormError(null);
      setDraft(toDraft(res.checklist.items));
      setRhDraft(toRhDraft(res.rh.items));
      setEditingKey(null);
      setEditingRhKey(null);
      await queryClient.invalidateQueries({ queryKey: ["admin-daily-checklist", vesselId] });
      await queryClient.invalidateQueries({ queryKey: ["admin-daily-rh", vesselId] });
      await queryClient.invalidateQueries({ queryKey: ["checklist-meta"] });
    },
    onError: (err) => {
      setOkMsg(null);
      setFormError(err instanceof ApiError ? err.message : "Gagal menyimpan form.");
    },
  });

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  function patchItem(key: string, patch: Partial<DraftItem>) {
    setDraft((prev) => prev.map((p) => (p.key === key ? { ...p, ...patch } : p)));
  }

  function moveItem(index: number, dir: -1 | 1) {
    const next = index + dir;
    if (next < 0 || next >= draft.length) return;
    setDraft((prev) => {
      const copy = [...prev];
      [copy[index], copy[next]] = [copy[next], copy[index]];
      return copy;
    });
  }

  function deleteItem(key: string, label: string) {
    const name = label.trim() || "item tanpa label";
    if (!window.confirm(`Hapus "${name}" dari daftar? Tekan simpan form agar perubahan tersimpan.`)) return;
    setDraft((prev) => prev.filter((p) => p.key !== key));
    if (editingKey === key) setEditingKey(null);
  }

  function addItem() {
    const key = `new-${Date.now()}`;
    setDraft((prev) => [
      ...prev,
      {
        key,
        code: "",
        label: "",
        order: prev.length + 1,
        is_active: true,
      },
    ]);
    setEditingKey(key);
  }

  function closeEditDialog() {
    editDialogRef.current?.close();
    setEditingKey(null);
  }

  function closeRhEditDialog() {
    editRhDialogRef.current?.close();
    setEditingRhKey(null);
  }

  function patchRhItem(key: string, patch: Partial<RhDraftItem>) {
    setRhDraft((prev) => prev.map((p) => (p.key === key ? { ...p, ...patch } : p)));
  }

  function moveRhItem(index: number, dir: -1 | 1) {
    const next = index + dir;
    if (next < 0 || next >= rhDraft.length) return;
    setRhDraft((prev) => {
      const copy = [...prev];
      [copy[index], copy[next]] = [copy[next], copy[index]];
      return copy;
    });
  }

  const vesselName = vessels.data?.items.find((v) => v.id === vesselId)?.name ?? "";
  const activeCount = useMemo(() => draft.filter((d) => d.is_active).length, [draft]);
  const rhActiveCount = useMemo(() => rhDraft.filter((d) => d.is_active).length, [rhDraft]);
  const ready =
    !!vesselId && !checklist.isLoading && !checklist.isError && !rhFields.isLoading && !rhFields.isError;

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
          <p>Kelola form</p>
          <h1>Form harian</h1>
          <span>
            Atur checklist harian dan slot running hours per kapal. Hanya baris aktif yang muncul di form KKM.
          </span>
        </div>
        {ready && draft.length > 0 ? (
          <div className="row row--wrap admin-legend">
            <span className="badge badge--info">{activeCount} checklist aktif</span>
            <span className="badge">{draft.length} item checklist</span>
            <span className="badge badge--info">{rhActiveCount} RH aktif</span>
          </div>
        ) : null}
      </header>

      {formError ? (
        <p className="field__error" role="alert">
          {formError}
        </p>
      ) : null}
      {okMsg ? (
        <p className="daily-draft-hint" role="status">
          {okMsg}
        </p>
      ) : null}

      <section className="island admin-filters stack">
        <div className="toolbar">
          <div className="field admin-template-vessel">
            <label className="field__label" htmlFor="vessel">
              Kapal yang diedit
            </label>
            <select
              id="vessel"
              className="select"
              value={vesselId}
              onChange={(e) => setVesselId(e.target.value)}
            >
              {(vessels.data?.items ?? []).map((v) => (
                <option key={v.id} value={v.id}>
                  {v.name}
                </option>
              ))}
            </select>
          </div>
        </div>
        <p className="t-footnote t-secondary">
          Urutan baris di bawah ini sama dengan urutan di form laporan KKM. Gunakan ikon aksi untuk edit, hapus, atau
          menggeser posisi. Simpan setelah selesai.
        </p>
      </section>

      {checklist.isLoading || rhFields.isLoading ? (
        <section className="admin-dashboard-loading" role="status">
          Memuat form harian kapal…
        </section>
      ) : null}
      {checklist.isError ? (
        <p className="field__error" role="alert">
          {checklist.error instanceof ApiError ? checklist.error.message : "Gagal memuat checklist."}
        </p>
      ) : null}
      {rhFields.isError ? (
        <p className="field__error" role="alert">
          {rhFields.error instanceof ApiError ? rhFields.error.message : "Gagal memuat field running hours."}
        </p>
      ) : null}

      {ready && draft.length === 0 ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-empty">
            <strong>Belum ada item untuk {vesselName || "kapal ini"}</strong>
            <span>Tambahkan item pertama agar KKM bisa mengisi daily check.</span>
          </div>
          <div className="row row--wrap">
            <button type="button" className="btn btn--tinted" onClick={addItem}>
              Tambah item pertama
            </button>
          </div>
        </section>
      ) : null}

      {ready && draft.length > 0 ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-heading admin-panel-heading--action">
            <div>
              <p>Checklist</p>
              <h2>{vesselName}</h2>
            </div>
            <button type="button" className="btn btn--tinted" onClick={addItem}>
              Tambah item
            </button>
          </div>

          <div className="table-wrap admin-template-table-wrap">
            <table className="table admin-template-table">
              <thead>
                <tr>
                  <th className="num !text-center" scope="col">No</th>
                  <th className="!text-center" scope="col">Label item</th>
                  <th className="!text-center" scope="col">Kode</th>
                  <th className="!text-center" scope="col">Status</th>
                  <th className="admin-template-actions !text-center" scope="col">
                    Aksi
                  </th>
                </tr>
              </thead>
              <tbody>
                {draft.map((item, idx) => {
                  const displayCode = item.code.trim() || slugHint(item.label) || "—";
                  const displayLabel = item.label.trim() || "—";
                  return (
                    <tr key={item.key}>
                      <td className="num">{idx + 1}</td>
                      <td>
                        <span className="t-subhead">{displayLabel}</span>
                      </td>
                      <td>
                        <span className="admin-template-code">{displayCode}</span>
                      </td>
                      <td>
                        <span className={item.is_active ? "badge badge--success" : "badge"}>
                          {item.is_active ? "Aktif" : "Nonaktif"}
                        </span>
                      </td>
                      <td>
                        <AdminItemActionButtons
                          idx={idx}
                          total={draft.length}
                          label={item.label}
                          onEdit={() => setEditingKey(item.key)}
                          onDelete={() => deleteItem(item.key, item.label)}
                          onMoveUp={() => moveItem(idx, -1)}
                          onMoveDown={() => moveItem(idx, 1)}
                        />
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>

          <div className="admin-template-mobile" aria-label="Daftar item (tampilan mobile)">
            {draft.map((item, idx) => {
              const displayCode = item.code.trim() || slugHint(item.label) || "—";
              const displayLabel = item.label.trim() || "Belum ada label";
              return (
                <article key={item.key} className="admin-template-card">
                  <div className="admin-template-card__head">
                    <div className="admin-template-card__meta">
                      <span className="admin-template-card__num">No. {idx + 1}</span>
                      <span className="admin-template-card__label">{displayLabel}</span>
                      <div className="row row--wrap">
                        <span className="admin-template-code">{displayCode}</span>
                        <span className={item.is_active ? "badge badge--success" : "badge"}>
                          {item.is_active ? "Aktif" : "Nonaktif"}
                        </span>
                      </div>
                    </div>
                    <AdminItemActionButtons
                      idx={idx}
                      total={draft.length}
                      label={item.label}
                      onEdit={() => setEditingKey(item.key)}
                      onDelete={() => deleteItem(item.key, item.label)}
                      onMoveUp={() => moveItem(idx, -1)}
                      onMoveDown={() => moveItem(idx, 1)}
                    />
                  </div>
                </article>
              );
            })}
          </div>

          <footer className="admin-template-savebar">
            <p className="admin-template-savebar__hint">
              Perubahan belum tersimpan sampai Anda menekan simpan. KKM melihat versi terbaru setelah disimpan.
            </p>
            <div className="row row--wrap">
              <button type="button" className="btn btn--plain" onClick={addItem}>
                Tambah item
              </button>
              <button
                type="button"
                className="btn"
                disabled={mutation.isPending || !vesselId}
                onClick={() => mutation.mutate()}
              >
                {mutation.isPending ? "Menyimpan…" : "Simpan form"}
              </button>
            </div>
          </footer>
        </section>
      ) : null}

      {ready && rhDraft.length > 0 ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-heading">
            <div>
              <p>Running hours</p>
              <h2>{vesselName}</h2>
            </div>
          </div>
          <p className="t-footnote t-secondary">
            Lima slot tetap (ME/P, ME/S, AE 1–3). Atur label tampilan, urutan, dan aktif/nonaktif di form KKM. Kolom
            database tidak berubah.
          </p>

          <div className="table-wrap admin-template-table-wrap">
            <table className="table admin-template-table">
              <thead>
                <tr>
                  <th className="num !text-center" scope="col">
                    No
                  </th>
                  <th className="!text-center" scope="col">
                    Label (KKM)
                  </th>
                  <th className="!text-center" scope="col">
                    Field
                  </th>
                  <th className="!text-center" scope="col">
                    Status
                  </th>
                  <th className="admin-template-actions !text-center" scope="col">
                    Aksi
                  </th>
                </tr>
              </thead>
              <tbody>
                {rhDraft.map((item, idx) => (
                  <tr key={item.key}>
                    <td className="num">{idx + 1}</td>
                    <td>
                      <span className="t-subhead">{item.label.trim() || "—"}</span>
                    </td>
                    <td>
                      <span className="admin-template-code">{item.field_key}</span>
                    </td>
                    <td>
                      <span className={item.is_active ? "badge badge--success" : "badge"}>
                        {item.is_active ? "Aktif" : "Nonaktif"}
                      </span>
                    </td>
                    <td>
                      <AdminItemActionButtons
                        idx={idx}
                        total={rhDraft.length}
                        label={item.label}
                        onEdit={() => setEditingRhKey(item.key)}
                        onDelete={() => undefined}
                        onMoveUp={() => moveRhItem(idx, -1)}
                        onMoveDown={() => moveRhItem(idx, +1)}
                        hideDelete
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      ) : null}

      <dialog
        ref={editDialogRef}
        className="modal"
        aria-labelledby="edit-item-title"
        onClose={() => setEditingKey(null)}
        onCancel={(e) => {
          e.preventDefault();
          closeEditDialog();
        }}
      >
        {editingItem ? (
          <>
            <div className="modal__header">
              <p className="banner__title" id="edit-item-title">
                Edit item
              </p>
            </div>
            <div className="modal__body stack">
              <ChecklistItemFields
                item={editingItem}
                idSuffix="-edit"
                onLabel={(value) => patchItem(editingItem.key, { label: value })}
                onCode={(value) => patchItem(editingItem.key, { code: value })}
                onActive={(value) => patchItem(editingItem.key, { is_active: value })}
              />
            </div>
            <div className="modal__actions">
              <button type="button" className="btn btn--tinted" onClick={closeEditDialog}>
                Selesai
              </button>
            </div>
          </>
        ) : null}
      </dialog>

      <dialog
        ref={editRhDialogRef}
        className="modal"
        aria-labelledby="edit-rh-title"
        onClose={() => setEditingRhKey(null)}
        onCancel={(e) => {
          e.preventDefault();
          closeRhEditDialog();
        }}
      >
        {editingRhItem ? (
          <>
            <div className="modal__header">
              <p className="banner__title" id="edit-rh-title">
                Edit field running hours
              </p>
              <p className="t-footnote t-secondary">Field: {editingRhItem.field_key}</p>
            </div>
            <div className="modal__body stack">
              <div className="field">
                <label className="field__label" htmlFor="rh-label-edit">
                  Label (tampil di KKM)
                </label>
                <input
                  id="rh-label-edit"
                  className="input"
                  value={editingRhItem.label}
                  onChange={(e) => patchRhItem(editingRhItem.key, { label: e.target.value })}
                />
              </div>
              <label className="admin-template-active check">
                <input
                  type="checkbox"
                  checked={editingRhItem.is_active}
                  onChange={(e) => patchRhItem(editingRhItem.key, { is_active: e.target.checked })}
                />
                <span>Aktif di form KKM</span>
              </label>
            </div>
            <div className="modal__actions">
              <button type="button" className="btn btn--tinted" onClick={closeRhEditDialog}>
                Selesai
              </button>
            </div>
          </>
        ) : null}
      </dialog>
    </AdminShell>
  );
}