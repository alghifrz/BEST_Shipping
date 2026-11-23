import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchAdminVesselChecklist,
  saveAdminVesselChecklist,
  type VesselChecklistItem,
} from "../api/vesselChecklist";
import { fetchVessels } from "../api/vessels";
import { AdminShell } from "../components/AdminShell";

type DraftItem = VesselChecklistItem & { key: string };

function toDraft(items: VesselChecklistItem[]): DraftItem[] {
  return items.map((it, i) => ({
    ...it,
    key: `${it.code || "new"}-${i}`,
  }));
}

function slugHint(label: string): string {
  return label
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_|_$/g, "")
    .slice(0, 64);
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

  const checklist = useQuery({
    queryKey: ["admin-daily-checklist", vesselId],
    queryFn: () => fetchAdminVesselChecklist(vesselId),
    enabled: me.data?.role === "admin" && !!vesselId,
  });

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
  }, [checklist.data]);

  const mutation = useMutation({
    mutationFn: () =>
      saveAdminVesselChecklist(
        vesselId,
        draft.map((d, i) => ({
          code: d.code.trim() || slugHint(d.label),
          label: d.label.trim(),
          order: i + 1,
          is_active: d.is_active,
        })),
      ),
    onSuccess: async (res) => {
      setOkMsg("Form harian kapal disimpan.");
      setFormError(null);
      setDraft(toDraft(res.items));
      await queryClient.invalidateQueries({ queryKey: ["admin-daily-checklist", vesselId] });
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

  function moveItem(index: number, dir: -1 | 1) {
    const next = index + dir;
    if (next < 0 || next >= draft.length) return;
    setDraft((prev) => {
      const copy = [...prev];
      const tmp = copy[index];
      copy[index] = copy[next];
      copy[next] = tmp;
      return copy;
    });
  }

  function addItem() {
    setDraft((prev) => [
      ...prev,
      {
        key: `new-${Date.now()}`,
        code: "",
        label: "",
        order: prev.length + 1,
        is_active: true,
      },
    ]);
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

  const vesselName = vessels.data?.items.find((v) => v.id === vesselId)?.name ?? "";

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <header className="stack stack--sm">
        <h1 className="t-title-1">Form harian</h1>
        <p className="t-subhead t-secondary">
          Atur item daily check per kapal. KKM hanya melihat item yang aktif.
        </p>
      </header>

      <section className="island stack">
        <div className="field">
          <label className="field__label" htmlFor="vessel">
            Kapal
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
        {vesselName ? (
          <p className="t-footnote t-secondary">
            {draft.filter((d) => d.is_active).length} aktif · {draft.length} total
          </p>
        ) : null}
      </section>

      {formError ? (
        <p className="field__error" role="alert">
          {formError}
        </p>
      ) : null}
      {okMsg ? <p className="t-body">{okMsg}</p> : null}

      {checklist.isLoading ? <p className="t-body t-secondary">Memuat checklist…</p> : null}
      {checklist.isError ? (
        <p className="field__error" role="alert">
          {checklist.error instanceof ApiError ? checklist.error.message : "Gagal memuat checklist."}
        </p>
      ) : null}

      {vesselId && draft.length > 0 ? (
        <section className="stack">
          <div className="list">
            {draft.map((item, idx) => (
              <div key={item.key} className="list__row list__row--stack">
                <div className="row row--between row--wrap">
                  <span className="t-caption t-muted">No. {idx + 1}</span>
                  <div className="row row--wrap" style={{ gap: "0.35rem" }}>
                    <button
                      type="button"
                      className="btn btn--plain"
                      disabled={idx === 0}
                      onClick={() => moveItem(idx, -1)}
                    >
                      Naik
                    </button>
                    <button
                      type="button"
                      className="btn btn--plain"
                      disabled={idx === draft.length - 1}
                      onClick={() => moveItem(idx, 1)}
                    >
                      Turun
                    </button>
                  </div>
                </div>
                <div className="field">
                  <label className="field__label" htmlFor={`label-${item.key}`}>
                    Label item
                  </label>
                  <input
                    id={`label-${item.key}`}
                    className="input"
                    value={item.label}
                    onChange={(e) =>
                      setDraft((prev) =>
                        prev.map((p) => (p.key === item.key ? { ...p, label: e.target.value } : p)),
                      )
                    }
                  />
                </div>
                <div className="field">
                  <label className="field__label" htmlFor={`code-${item.key}`}>
                    Kode (opsional)
                  </label>
                  <input
                    id={`code-${item.key}`}
                    className="input"
                    value={item.code}
                    placeholder={slugHint(item.label) || "otomatis dari label"}
                    onChange={(e) =>
                      setDraft((prev) =>
                        prev.map((p) => (p.key === item.key ? { ...p, code: e.target.value } : p)),
                      )
                    }
                  />
                </div>
                <label className="check">
                  <input
                    type="checkbox"
                    checked={item.is_active}
                    onChange={(e) =>
                      setDraft((prev) =>
                        prev.map((p) =>
                          p.key === item.key ? { ...p, is_active: e.target.checked } : p,
                        ),
                      )
                    }
                  />
                  <span>Aktif di form KKM</span>
                </label>
              </div>
            ))}
          </div>

          <div className="row row--wrap">
            <button type="button" className="btn btn--tinted" onClick={addItem}>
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
        </section>
      ) : null}
    </AdminShell>
  );
}
