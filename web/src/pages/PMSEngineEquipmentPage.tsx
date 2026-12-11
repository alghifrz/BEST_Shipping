import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchEngineOverview,
  saveEngineCategory,
} from "../api/pms";
import type { EngineTask } from "../api/pms";
import { AppChrome } from "../components/AppChrome";
import { PMSCategorySaveDialogs } from "../components/pms/PMSCategorySaveDialogs";
import { dueLabel, dueTone, intervalLabel, isTaskChecked } from "../lib/pms";

const INTERVAL_ORDER = ["DAILY", "WEEKLY", "WEEKS", "MONTHLY", "MONTHS", "HOURS"] as const;

export function PMSEngineEquipmentPage() {
  const { equipmentID = "" } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const overview = useQuery({
    queryKey: ["pms", "engine"],
    queryFn: () => fetchEngineOverview(),
    enabled: me.data?.role === "kkm",
  });
  const equipment = overview.data?.equipment.find((item) => item.id === equipmentID);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [confirmSaveOpen, setConfirmSaveOpen] = useState(false);
  const [saveSuccess, setSaveSuccess] = useState<string | null>(null);
  const [draftChecks, setDraftChecks] = useState<Record<string, boolean>>({});
  const [savedChecks, setSavedChecks] = useState<Record<string, boolean>>({});

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (!equipment) return;
    const checks = Object.fromEntries(
      equipment.tasks.map((task) => [task.id, isTaskChecked(task)]),
    );
    setDraftChecks(checks);
    setSavedChecks(checks);
  }, [equipment]);

  const groups = useMemo(() => {
    if (!equipment) return [];
    return INTERVAL_ORDER.flatMap((kind) => {
      const tasks = equipment.tasks.filter((task) => task.interval_kind === kind);
      if (kind === "MONTHS" || kind === "HOURS") {
        const values = [...new Set(tasks.map((task) => task.interval_value ?? 0))].sort((a, b) => a - b);
        return values.map((value) => ({
          key: `${kind}-${value}`,
          label: intervalLabel(tasks.find((task) => task.interval_value === value) as EngineTask),
          tasks: tasks.filter((task) => task.interval_value === value),
        }));
      }
      return tasks.length > 0 ? [{ key: kind, label: intervalLabel(tasks[0]), tasks }] : [];
    });
  }, [equipment]);

  const mutation = useMutation({
    mutationFn: () => {
      if (!equipment) throw new Error("Peralatan belum dipilih");
      return saveEngineCategory(
        equipment.id,
        equipment.tasks.map((task) => ({
          task_template_id: task.id,
          checked: draftChecks[task.id] ?? false,
        })),
      );
    },
    onSuccess: async (data) => {
      queryClient.setQueryData(["pms", "engine"], data);
      setFeedback(null);
      setSaveSuccess("Checklist PMS berhasil dicatat.");
      await queryClient.invalidateQueries({ queryKey: ["notifications"] });
    },
    onError: (error) => {
      setSaveSuccess(null);
      setFeedback(error instanceof ApiError ? error.message : "Pemeriksaan belum dapat disimpan.");
    },
  });

  const dirty = equipment?.tasks.some(
    (task) => (draftChecks[task.id] ?? false) !== (savedChecks[task.id] ?? false),
  ) ?? false;

  const checkedCount =
    equipment?.tasks.filter((task) => draftChecks[task.id] ?? isTaskChecked(task)).length ?? 0;
  const totalCount = equipment?.tasks.length ?? 0;

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  if (!me.data) {
    return (
      <main className="container page">
        <div className="island">
          <p className="t-body t-secondary">Memuat akun…</p>
        </div>
      </main>
    );
  }

  return (
    <AppChrome me={me.data} onLogout={onLogout} withCtaDock>
      <header className="stack stack--sm pms-equipment-header">
        <p className="t-caption t-muted">PMS Engine</p>
        <h1 className="t-title-2">{equipment?.label ?? "Kategori peralatan"}</h1>
        <p className="t-footnote t-secondary">
          Centang pekerjaan setelah pemeriksaan selesai. Tanggal dan running hours dicatat otomatis.
        </p>
        {equipment ? (
          <p className="pms-equipment-header__summary">
            <span>{equipment.tasks.length} pekerjaan</span>
            <span aria-hidden="true">·</span>
            <span>Ketuk item untuk mencatat</span>
          </p>
        ) : null}
      </header>

      {overview.isLoading ? (
        <div className="island" role="status">
          <p className="t-body t-secondary">Memuat pekerjaan kategori…</p>
        </div>
      ) : null}

      {overview.isError ? (
        <div className="island stack stack--sm" role="alert">
          <p className="empty__title">Pekerjaan belum dapat dimuat</p>
          <p className="t-body t-secondary">
            {overview.error instanceof ApiError ? overview.error.message : "Periksa koneksi lalu coba lagi."}
          </p>
          <button type="button" className="btn btn--tinted" onClick={() => overview.refetch()}>
            Muat ulang
          </button>
        </div>
      ) : null}

      {overview.data && !equipment ? (
        <div className="island empty">
          <p className="empty__title">Kategori tidak ditemukan</p>
          <p className="t-body t-secondary">Kembali ke daftar kategori dan pilih peralatan yang tersedia.</p>
        </div>
      ) : null}

      {equipment && equipment.tasks.length === 0 ? (
        <div className="island empty">
          <p className="empty__title">Belum ada pekerjaan</p>
          <p className="t-body t-secondary">Template pekerjaan kategori ini belum disiapkan.</p>
        </div>
      ) : null}

      {feedback ? (
        <p className={mutation.isError ? "field__error" : "pms-task-feedback"} role={mutation.isError ? "alert" : "status"}>
          {feedback}
        </p>
      ) : null}

      <div className="pms-task-groups">
        {groups.map((group) => (
          <section key={group.key} className="pms-task-section">
            <div className="pms-task-section__header">
              <h2>{group.label}</h2>
              <span>{group.tasks.length} item</span>
            </div>
            <div className="list pms-task-list">
              {group.tasks.map((task) => {
                const checked = draftChecks[task.id] ?? isTaskChecked(task);
                return (
                <label key={task.id} className="list__row pms-task-row">
                  <input
                    type="checkbox"
                    checked={checked}
                    disabled={mutation.isPending}
                    onChange={(event) => {
                      setFeedback(null);
                      setDraftChecks((current) => ({
                        ...current,
                        [task.id]: event.target.checked,
                      }));
                    }}
                  />
                  <span className="pms-task-row__body">
                    <span className="pms-task-row__title">{task.title}</span>
                    <span className="pms-task-row__meta">
                      <span>
                        {task.last_done_on ? `Terakhir ${task.last_done_on}` : "Belum pernah dicatat"}
                        {task.last_rh_at_done != null ? ` · RH ${task.last_rh_at_done}` : ""}
                      </span>
                      <span className={`pms-task-row__due${dueTone(task)}`}>{dueLabel(task)}</span>
                    </span>
                  </span>
                </label>
                );
              })}
            </div>
          </section>
        ))}
      </div>

      {equipment ? (
        <PMSCategorySaveDialogs
          contextLabel={equipment.label}
          checkedCount={checkedCount}
          totalCount={totalCount}
          confirmOpen={confirmSaveOpen}
          successMessage={saveSuccess}
          pending={mutation.isPending}
          onRequestCloseConfirm={() => setConfirmSaveOpen(false)}
          onConfirmSave={() => mutation.mutate()}
          onCloseSuccess={() => setSaveSuccess(null)}
        />
      ) : null}

      <div className="cta-dock">
        <button
          type="button"
          className="btn btn--block"
          disabled={!dirty || mutation.isPending}
          onClick={() => {
            setFeedback(null);
            setSaveSuccess(null);
            setConfirmSaveOpen(true);
          }}
        >
          {mutation.isPending ? "Mengirim…" : "Kirim checklist"}
        </button>
      </div>
    </AppChrome>
  );
}
