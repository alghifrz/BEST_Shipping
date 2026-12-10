import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import type { EngineTask } from "../api/pms";
import {
  createPMSCategory,
  createPMSTask,
  deletePMSTask,
  fetchAdminPMSTemplates,
  movePMSTask,
  updatePMSCategory,
  updatePMSTask,
  type PMSTemplateCategory,
  type PMSTemplateTask,
  type UpdatePMSTaskInput,
} from "../api/pmsAdmin";
import { AdminItemActionButtons } from "../components/AdminItemActions";
import { AdminPageHeader } from "../components/AdminPageHeader";
import { AdminShell } from "../components/AdminShell";
import { intervalLabel } from "../lib/pms";

type Department = "engine" | "deck";

const INTERVAL_KINDS = ["DAILY", "WEEKLY", "WEEKS", "MONTHLY", "MONTHS", "HOURS"] as const;

function taskIntervalLabel(task: { interval_kind: EngineTask["interval_kind"]; interval_value: number | null }) {
  return intervalLabel(task as EngineTask);
}

function needsIntervalValue(kind: string) {
  return kind === "WEEKS" || kind === "MONTHS" || kind === "HOURS";
}

function TaskFormFields({
  department,
  title,
  code,
  intervalKind,
  intervalValue,
  isAdvisory,
  isActive,
  idSuffix,
  onTitle,
  onCode,
  onIntervalKind,
  onIntervalValue,
  onAdvisory,
  onActive,
  showActive,
}: {
  department: Department;
  title: string;
  code: string;
  intervalKind: EngineTask["interval_kind"];
  intervalValue: string;
  isAdvisory: boolean;
  isActive: boolean;
  idSuffix: string;
  onTitle: (v: string) => void;
  onCode: (v: string) => void;
  onIntervalKind: (v: EngineTask["interval_kind"]) => void;
  onIntervalValue: (v: string) => void;
  onAdvisory: (v: boolean) => void;
  onActive: (v: boolean) => void;
  showActive: boolean;
}) {
  return (
    <>
      <div className="field">
        <label className="field__label" htmlFor={`pms-title${idSuffix}`}>
          Judul pekerjaan
        </label>
        <input
          id={`pms-title${idSuffix}`}
          className="input"
          value={title}
          onChange={(e) => onTitle(e.target.value)}
        />
      </div>
      <div className="field">
        <label className="field__label" htmlFor={`pms-code${idSuffix}`}>
          Kode (unik, opsional)
        </label>
        <input id={`pms-code${idSuffix}`} className="input" value={code} onChange={(e) => onCode(e.target.value)} />
      </div>
      <div className="field">
        <label className="field__label" htmlFor={`pms-interval${idSuffix}`}>
          Interval
        </label>
        <select
          id={`pms-interval${idSuffix}`}
          className="select"
          value={intervalKind}
          onChange={(e) => onIntervalKind(e.target.value as EngineTask["interval_kind"])}
        >
          {INTERVAL_KINDS.map((k) => (
            <option key={k} value={k}>
              {k}
            </option>
          ))}
        </select>
      </div>
      {needsIntervalValue(intervalKind) ? (
        <div className="field">
          <label className="field__label" htmlFor={`pms-interval-val${idSuffix}`}>
            Nilai interval
          </label>
          <input
            id={`pms-interval-val${idSuffix}`}
            className="input"
            inputMode="numeric"
            value={intervalValue}
            onChange={(e) => onIntervalValue(e.target.value)}
          />
        </div>
      ) : null}
      {department === "engine" ? (
        <label className="admin-template-active check">
          <input type="checkbox" checked={isAdvisory} onChange={(e) => onAdvisory(e.target.checked)} />
          <span>Pekerjaan advisory (tidak dipantau jatuh tempo)</span>
        </label>
      ) : null}
      {showActive ? (
        <label className="admin-template-active check">
          <input type="checkbox" checked={isActive} onChange={(e) => onActive(e.target.checked)} />
          <span>Aktif di checklist KKM</span>
        </label>
      ) : null}
    </>
  );
}

export function AdminPMSTasksPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });

  const [department, setDepartment] = useState<Department>("engine");
  const [categoryId, setCategoryId] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [okMsg, setOkMsg] = useState<string | null>(null);

  const [categoryDialogOpen, setCategoryDialogOpen] = useState(false);
  const [categoryEditOpen, setCategoryEditOpen] = useState(false);
  const [newCatCode, setNewCatCode] = useState("");
  const [newCatName, setNewCatName] = useState("");
  const [editCatName, setEditCatName] = useState("");

  const [editingTask, setEditingTask] = useState<PMSTemplateTask | null>(null);
  const [creatingTask, setCreatingTask] = useState(false);
  const [taskTitle, setTaskTitle] = useState("");
  const [taskCode, setTaskCode] = useState("");
  const [taskInterval, setTaskInterval] = useState<EngineTask["interval_kind"]>("DAILY");
  const [taskIntervalValue, setTaskIntervalValue] = useState("");
  const [taskAdvisory, setTaskAdvisory] = useState(false);
  const [taskActive, setTaskActive] = useState(true);

  const taskDialogRef = useRef<HTMLDialogElement>(null);
  const categoryDialogRef = useRef<HTMLDialogElement>(null);
  const categoryEditRef = useRef<HTMLDialogElement>(null);

  const catalog = useQuery({
    queryKey: ["admin-pms-catalog", department],
    queryFn: () => fetchAdminPMSTemplates(department),
    enabled: me.data?.role === "admin",
  });

  const applyCatalog = async (data: Awaited<ReturnType<typeof fetchAdminPMSTemplates>>) => {
    queryClient.setQueryData(["admin-pms-catalog", department], data);
    setOkMsg("Perubahan disimpan.");
    setFormError(null);
  };

  const saveCategory = useMutation({
    mutationFn: () =>
      createPMSCategory({
        department,
        code: newCatCode.trim().toUpperCase(),
        name: newCatName.trim(),
      }),
    onSuccess: async (data) => {
      await applyCatalog(data);
      setCategoryDialogOpen(false);
      if (data.categories.length) setCategoryId(data.categories[data.categories.length - 1].id);
    },
    onError: (e) => setFormError(e instanceof ApiError ? e.message : "Gagal menambah kategori."),
  });

  const patchCategory = useMutation({
    mutationFn: () => updatePMSCategory(categoryId, editCatName.trim()),
    onSuccess: async (data) => {
      await applyCatalog(data);
      setCategoryEditOpen(false);
    },
    onError: (e) => setFormError(e instanceof ApiError ? e.message : "Gagal mengubah kategori."),
  });

  const saveTask = useMutation({
    mutationFn: () => {
      const intervalValue = needsIntervalValue(taskInterval)
        ? Number.parseInt(taskIntervalValue, 10)
        : null;
      if (editingTask) {
        const body: UpdatePMSTaskInput = {
          title: taskTitle.trim(),
          code: taskCode.trim(),
          interval_kind: taskInterval,
          interval_value: intervalValue,
          is_advisory: taskAdvisory,
          is_active: taskActive,
        };
        return updatePMSTask(editingTask.id, body);
      }
      return createPMSTask({
        equipment_type_id: categoryId,
        title: taskTitle.trim(),
        code: taskCode.trim() || undefined,
        interval_kind: taskInterval,
        interval_value: intervalValue,
        is_advisory: taskAdvisory,
      });
    },
    onSuccess: async (data) => {
      await applyCatalog(data);
      closeTaskDialog();
    },
    onError: (e) => setFormError(e instanceof ApiError ? e.message : "Gagal menyimpan pekerjaan."),
  });

  const removeTask = useMutation({
    mutationFn: (id: string) => deletePMSTask(id),
    onSuccess: applyCatalog,
    onError: (e) => setFormError(e instanceof ApiError ? e.message : "Gagal menghapus pekerjaan."),
  });

  const reorderTask = useMutation({
    mutationFn: ({ id, direction }: { id: string; direction: -1 | 1 }) => movePMSTask(id, direction),
    onSuccess: applyCatalog,
    onError: (e) => setFormError(e instanceof ApiError ? e.message : "Gagal mengubah urutan."),
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/pms", { replace: true });
  }, [me.data, navigate]);

  const categories = catalog.data?.categories ?? [];

  useEffect(() => {
    if (!categories.length) {
      setCategoryId("");
      return;
    }
    if (!categoryId || !categories.some((c) => c.id === categoryId)) {
      setCategoryId(categories[0].id);
    }
  }, [categories, categoryId]);

  useEffect(() => {
    if (categoryDialogOpen) categoryDialogRef.current?.showModal();
    else categoryDialogRef.current?.close();
  }, [categoryDialogOpen]);

  useEffect(() => {
    if (categoryEditOpen) categoryEditRef.current?.showModal();
    else categoryEditRef.current?.close();
  }, [categoryEditOpen]);

  useEffect(() => {
    if (editingTask || creatingTask) {
      if (!taskDialogRef.current?.open) taskDialogRef.current?.showModal();
    } else {
      taskDialogRef.current?.close();
    }
  }, [editingTask, creatingTask]);

  const selectedCategory: PMSTemplateCategory | null = useMemo(
    () => categories.find((c) => c.id === categoryId) ?? null,
    [categories, categoryId],
  );

  const tasks = selectedCategory?.tasks ?? [];

  const taskCount = useMemo(() => categories.reduce((sum, c) => sum + c.tasks.length, 0), [categories]);
  const activeTaskCount = useMemo(
    () => categories.reduce((sum, c) => sum + c.tasks.filter((t) => t.is_active).length, 0),
    [categories],
  );

  function openCreateTask() {
    setEditingTask(null);
    setCreatingTask(true);
    setTaskTitle("");
    setTaskCode("");
    setTaskInterval("DAILY");
    setTaskIntervalValue("");
    setTaskAdvisory(false);
    setTaskActive(true);
  }

  function openEditTask(task: PMSTemplateTask) {
    setCreatingTask(false);
    setEditingTask(task);
    setTaskTitle(task.title);
    setTaskCode(task.code);
    setTaskInterval(task.interval_kind);
    setTaskIntervalValue(task.interval_value != null ? String(task.interval_value) : "");
    setTaskAdvisory(task.is_advisory);
    setTaskActive(task.is_active);
  }

  function closeTaskDialog() {
    taskDialogRef.current?.close();
    setEditingTask(null);
    setCreatingTask(false);
  }

  function openCategoryCreate() {
    setNewCatCode("");
    setNewCatName("");
    setCategoryDialogOpen(true);
  }

  function openCategoryEdit() {
    if (!selectedCategory) return;
    setEditCatName(selectedCategory.name);
    setCategoryEditOpen(true);
  }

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
        eyebrow="Kelola form"
        title="Form PMS"
        description={
          <>
            <span>
              Master checklist Engine dan Deck: kategori, pekerjaan per kategori, dan interval. Berlaku untuk semua
              kapal.
            </span>
            <p className="t-footnote">
              <Link to="/admin/pms-kapal">PMS kapal</Link> — pilih kategori/slot yang aktif tiap kapal.
            </p>
          </>
        }
        actions={
          catalog.data ? (
            <>
              <span className="badge badge--info">{categories.length} kategori</span>
              <span className="badge">{activeTaskCount} aktif</span>
              <span className="badge">{taskCount} pekerjaan</span>
            </>
          ) : null
        }
      />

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
        <div className="admin-seg" role="group" aria-label="Departemen PMS">
          {(
            [
              ["engine", "Engine"],
              ["deck", "Deck"],
            ] as const
          ).map(([key, label]) => (
            <button
              key={key}
              type="button"
              className={`admin-seg__item${department === key ? " admin-seg__item--active" : ""}`}
              onClick={() => {
                setDepartment(key);
                setCategoryId("");
              }}
            >
              {label}
            </button>
          ))}
        </div>
        <div className="toolbar">
          <div className="field admin-template-vessel">
            <label className="field__label" htmlFor="pms-category">
              Kategori
            </label>
            <select
              id="pms-category"
              className="select"
              value={categoryId}
              disabled={!categories.length}
              onChange={(e) => setCategoryId(e.target.value)}
            >
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name} ({c.tasks.length})
                </option>
              ))}
            </select>
          </div>
          <button type="button" className="btn btn--plain" onClick={openCategoryCreate}>
            Kategori baru
          </button>
          <button type="button" className="btn btn--plain" disabled={!selectedCategory} onClick={openCategoryEdit}>
            Ubah nama
          </button>
        </div>
      </section>

      {catalog.isLoading ? (
        <section className="admin-dashboard-loading" role="status">
          Memuat master PMS…
        </section>
      ) : null}
      {catalog.isError ? (
        <p className="field__error" role="alert">
          {catalog.error instanceof ApiError ? catalog.error.message : "Gagal memuat master PMS."}
        </p>
      ) : null}

      {catalog.data && categories.length === 0 ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-empty">
            <strong>Belum ada kategori {department === "engine" ? "Engine" : "Deck"}</strong>
            <span>Tambahkan kategori baru atau jalankan seed/impor di server.</span>
          </div>
          <button type="button" className="btn btn--tinted" onClick={openCategoryCreate}>
            Tambah kategori pertama
          </button>
        </section>
      ) : null}

      {selectedCategory ? (
        <section className="admin-dashboard-panel">
          <div className="admin-panel-heading admin-panel-heading--action">
            <div>
              <p>{department === "engine" ? "Engine" : "Deck"}</p>
              <h2>{selectedCategory.name}</h2>
            </div>
            <div className="row row--wrap">
              <span className="t-footnote t-muted">{selectedCategory.code}</span>
              <button type="button" className="btn btn--tinted" onClick={openCreateTask}>
                Tambah pekerjaan
              </button>
            </div>
          </div>

          {tasks.length === 0 ? (
            <div className="admin-panel-empty">
              <strong>Belum ada pekerjaan</strong>
              <span>Tambahkan pekerjaan untuk kategori ini.</span>
            </div>
          ) : (
            <>
              <div className="table-wrap admin-template-table-wrap">
                <table className="table admin-template-table">
                  <thead>
                    <tr>
                      <th className="num" scope="col">
                        No
                      </th>
                      <th scope="col">Judul pekerjaan</th>
                      <th scope="col">Kode</th>
                      <th scope="col">Interval</th>
                      <th scope="col">Status</th>
                      <th className="admin-template-actions" scope="col">
                        Aksi
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {tasks.map((task, idx) => (
                      <tr key={task.id}>
                        <td className="num">{idx + 1}</td>
                        <td>
                          <span className="t-subhead">{task.title}</span>
                          {task.is_advisory ? <span className="badge badge--warning">Advisory</span> : null}
                        </td>
                        <td>
                          <span className="admin-template-code">{task.code.trim() || "—"}</span>
                        </td>
                        <td>
                          <span className="t-footnote">{taskIntervalLabel(task)}</span>
                        </td>
                        <td>
                          <span className={task.is_active ? "badge badge--success" : "badge"}>
                            {task.is_active ? "Aktif" : "Nonaktif"}
                          </span>
                        </td>
                        <td>
                          <AdminItemActionButtons
                            idx={idx}
                            total={tasks.length}
                            label={task.title}
                            onEdit={() => openEditTask(task)}
                            onDelete={() => {
                              if (!window.confirm(`Nonaktifkan pekerjaan "${task.title}"?`)) return;
                              removeTask.mutate(task.id);
                            }}
                            onMoveUp={() => reorderTask.mutate({ id: task.id, direction: -1 })}
                            onMoveDown={() => reorderTask.mutate({ id: task.id, direction: 1 })}
                          />
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="admin-template-mobile" aria-label="Daftar pekerjaan (tampilan mobile)">
                {tasks.map((task, idx) => (
                  <article key={task.id} className="admin-template-card">
                    <div className="admin-template-card__head">
                      <div className="admin-template-card__meta">
                        <span className="admin-template-card__num">No. {idx + 1}</span>
                        <span className="admin-template-card__label">{task.title}</span>
                        <div className="row row--wrap">
                          <span className="admin-template-code">{task.code.trim() || "—"}</span>
                          <span className="t-footnote">{taskIntervalLabel(task)}</span>
                          {task.is_advisory ? <span className="badge badge--warning">Advisory</span> : null}
                          <span className={task.is_active ? "badge badge--success" : "badge"}>
                            {task.is_active ? "Aktif" : "Nonaktif"}
                          </span>
                        </div>
                      </div>
                      <AdminItemActionButtons
                        idx={idx}
                        total={tasks.length}
                        label={task.title}
                        onEdit={() => openEditTask(task)}
                        onDelete={() => {
                          if (!window.confirm(`Nonaktifkan pekerjaan "${task.title}"?`)) return;
                          removeTask.mutate(task.id);
                        }}
                        onMoveUp={() => reorderTask.mutate({ id: task.id, direction: -1 })}
                        onMoveDown={() => reorderTask.mutate({ id: task.id, direction: 1 })}
                      />
                    </div>
                  </article>
                ))}
              </div>
            </>
          )}
        </section>
      ) : null}

      <dialog
        ref={categoryDialogRef}
        className="modal"
        aria-labelledby="new-cat-title"
        onClose={() => setCategoryDialogOpen(false)}
      >
        <div className="modal__header">
          <p className="banner__title" id="new-cat-title">
            Kategori baru
          </p>
        </div>
        <div className="modal__body stack">
          <div className="field">
            <label className="field__label" htmlFor="new-cat-code">
              Kode (huruf besar, underscore)
            </label>
            <input
              id="new-cat-code"
              className="input"
              value={newCatCode}
              onChange={(e) => setNewCatCode(e.target.value.toUpperCase())}
            />
          </div>
          <div className="field">
            <label className="field__label" htmlFor="new-cat-name">
              Nama kategori
            </label>
            <input id="new-cat-name" className="input" value={newCatName} onChange={(e) => setNewCatName(e.target.value)} />
          </div>
        </div>
        <div className="modal__actions">
          <button type="button" className="btn btn--plain" onClick={() => setCategoryDialogOpen(false)}>
            Batal
          </button>
          <button
            type="button"
            className="btn btn--tinted"
            disabled={saveCategory.isPending}
            onClick={() => saveCategory.mutate()}
          >
            Simpan
          </button>
        </div>
      </dialog>

      <dialog
        ref={categoryEditRef}
        className="modal"
        aria-labelledby="edit-cat-title"
        onClose={() => setCategoryEditOpen(false)}
      >
        <div className="modal__header">
          <p className="banner__title" id="edit-cat-title">
            Ubah nama kategori
          </p>
        </div>
        <div className="modal__body">
          <div className="field">
            <label className="field__label" htmlFor="edit-cat-name">
              Nama
            </label>
            <input
              id="edit-cat-name"
              className="input"
              value={editCatName}
              onChange={(e) => setEditCatName(e.target.value)}
            />
          </div>
        </div>
        <div className="modal__actions">
          <button type="button" className="btn btn--plain" onClick={() => setCategoryEditOpen(false)}>
            Batal
          </button>
          <button
            type="button"
            className="btn btn--tinted"
            disabled={patchCategory.isPending}
            onClick={() => patchCategory.mutate()}
          >
            Simpan
          </button>
        </div>
      </dialog>

      <dialog
        ref={taskDialogRef}
        className="modal"
        aria-labelledby="task-form-title"
        onClose={closeTaskDialog}
      >
        <div className="modal__header">
          <p className="banner__title" id="task-form-title">
            {editingTask ? "Edit pekerjaan" : "Pekerjaan baru"}
          </p>
        </div>
        <div className="modal__body stack">
          <TaskFormFields
            department={department}
            title={taskTitle}
            code={taskCode}
            intervalKind={taskInterval}
            intervalValue={taskIntervalValue}
            isAdvisory={taskAdvisory}
            isActive={taskActive}
            idSuffix="-task"
            onTitle={setTaskTitle}
            onCode={setTaskCode}
            onIntervalKind={setTaskInterval}
            onIntervalValue={setTaskIntervalValue}
            onAdvisory={setTaskAdvisory}
            onActive={setTaskActive}
            showActive={!!editingTask}
          />
        </div>
        <div className="modal__actions">
          <button type="button" className="btn btn--plain" onClick={closeTaskDialog}>
            Batal
          </button>
          <button type="button" className="btn btn--tinted" disabled={saveTask.isPending} onClick={() => saveTask.mutate()}>
            Simpan
          </button>
        </div>
      </dialog>
    </AdminShell>
  );
}