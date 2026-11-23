import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchAdminVesselPMSTasks,
  saveAdminVesselPMSTasks,
  type VesselPMSTask,
} from "../api/vesselPMSTasks";
import { fetchVessels } from "../api/vessels";
import { AdminShell } from "../components/AdminShell";

type Draft = VesselPMSTask & { key: string };

function toDraft(items: VesselPMSTask[]): Draft[] {
  return items.map((it, i) => ({ ...it, key: `${it.code}-${i}` }));
}

export function AdminPMSTasksPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: me.data?.role === "admin",
  });
  const [vesselId, setVesselId] = useState("");
  const [dept, setDept] = useState<"engine" | "deck" | "all">("all");
  const [draft, setDraft] = useState<Draft[]>([]);
  const [formError, setFormError] = useState<string | null>(null);
  const [okMsg, setOkMsg] = useState<string | null>(null);

  const tasks = useQuery({
    queryKey: ["admin-pms-tasks", vesselId],
    queryFn: () => fetchAdminVesselPMSTasks(vesselId),
    enabled: me.data?.role === "admin" && !!vesselId,
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/pms", { replace: true });
  }, [me.data, navigate]);

  useEffect(() => {
    const list = vessels.data?.items ?? [];
    if (!list.length) return;
    if (!vesselId || !list.some((v) => v.id === vesselId)) setVesselId(list[0].id);
  }, [vessels.data, vesselId]);

  useEffect(() => {
    if (!tasks.data) return;
    setDraft(toDraft(tasks.data.items));
    setFormError(null);
    setOkMsg(null);
  }, [tasks.data]);

  const mutation = useMutation({
    mutationFn: () =>
      saveAdminVesselPMSTasks(
        vesselId,
        draft.map((d, i) => ({
          code: d.code.trim(),
          title: d.title.trim(),
          department: d.department,
          order: i + 1,
          is_active: d.is_active,
        })),
      ),
    onSuccess: async (res) => {
      setOkMsg("Template PMS kapal disimpan. Generate ulang bulan agar checklist terbuka terbarui.");
      setFormError(null);
      setDraft(toDraft(res.items));
      await queryClient.invalidateQueries({ queryKey: ["admin-pms-tasks", vesselId] });
    },
    onError: (e) => {
      setOkMsg(null);
      setFormError(e instanceof ApiError ? e.message : "Gagal menyimpan.");
    },
  });

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  const visible = draft.filter((d) => dept === "all" || d.department === dept);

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
      <header className="stack stack--sm">
        <h1 className="t-title-1">Form PMS</h1>
        <p className="t-subhead t-secondary">
          Atur pekerjaan PMS bulanan per kapal (Engine & Deck). Item nonaktif tidak ikut generate.
        </p>
      </header>

      <section className="island stack">
        <div className="field">
          <label className="field__label" htmlFor="vessel">
            Kapal
          </label>
          <select id="vessel" className="select" value={vesselId} onChange={(e) => setVesselId(e.target.value)}>
            {(vessels.data?.items ?? []).map((v) => (
              <option key={v.id} value={v.id}>
                {v.name}
              </option>
            ))}
          </select>
        </div>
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
      </section>

      {formError ? (
        <p className="field__error" role="alert">
          {formError}
        </p>
      ) : null}
      {okMsg ? <p className="t-body">{okMsg}</p> : null}
      {tasks.isLoading ? <p className="t-body t-secondary">Memuat…</p> : null}

      {vesselId ? (
        <section className="stack">
          <div className="list">
            {visible.map((item) => {
              const idx = draft.findIndex((d) => d.key === item.key);
              return (
                <div key={item.key} className="list__row list__row--stack">
                  <div className="row row--between row--wrap">
                    <span className="t-caption t-muted">
                      {item.department === "engine" ? "Engine" : "Deck"} · #{idx + 1}
                    </span>
                    <div className="row" style={{ gap: "0.35rem" }}>
                      <button
                        type="button"
                        className="btn btn--plain"
                        disabled={idx <= 0}
                        onClick={() => {
                          if (idx <= 0) return;
                          setDraft((prev) => {
                            const copy = [...prev];
                            [copy[idx - 1], copy[idx]] = [copy[idx], copy[idx - 1]];
                            return copy;
                          });
                        }}
                      >
                        Naik
                      </button>
                      <button
                        type="button"
                        className="btn btn--plain"
                        disabled={idx < 0 || idx >= draft.length - 1}
                        onClick={() => {
                          if (idx < 0 || idx >= draft.length - 1) return;
                          setDraft((prev) => {
                            const copy = [...prev];
                            [copy[idx], copy[idx + 1]] = [copy[idx + 1], copy[idx]];
                            return copy;
                          });
                        }}
                      >
                        Turun
                      </button>
                    </div>
                  </div>
                  <div className="field">
                    <label className="field__label">Judul pekerjaan</label>
                    <input
                      className="input"
                      value={item.title}
                      onChange={(e) =>
                        setDraft((prev) =>
                          prev.map((p) => (p.key === item.key ? { ...p, title: e.target.value } : p)),
                        )
                      }
                    />
                  </div>
                  <div className="field">
                    <label className="field__label">Kode</label>
                    <input
                      className="input"
                      value={item.code}
                      onChange={(e) =>
                        setDraft((prev) =>
                          prev.map((p) => (p.key === item.key ? { ...p, code: e.target.value } : p)),
                        )
                      }
                    />
                  </div>
                  <div className="field">
                    <label className="field__label">Departemen</label>
                    <select
                      className="select"
                      value={item.department}
                      onChange={(e) =>
                        setDraft((prev) =>
                          prev.map((p) =>
                            p.key === item.key ? { ...p, department: e.target.value } : p,
                          ),
                        )
                      }
                    >
                      <option value="engine">Engine</option>
                      <option value="deck">Deck</option>
                    </select>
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
                    <span>Aktif (ikut generate checklist)</span>
                  </label>
                </div>
              );
            })}
          </div>
          <div className="row row--wrap">
            <button
              type="button"
              className="btn btn--tinted"
              onClick={() =>
                setDraft((prev) => [
                  ...prev,
                  {
                    key: `new-${Date.now()}`,
                    code: "",
                    title: "",
                    department: dept === "deck" ? "deck" : "engine",
                    order: prev.length + 1,
                    is_active: true,
                  },
                ])
              }
            >
              Tambah item
            </button>
            <button
              type="button"
              className="btn"
              disabled={mutation.isPending}
              onClick={() => mutation.mutate()}
            >
              {mutation.isPending ? "Menyimpan…" : "Simpan template"}
            </button>
          </div>
        </section>
      ) : null}
    </AdminShell>
  );
}
