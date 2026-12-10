import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import {
  fetchPMSChecklist,
  PMS_STATUS_LABELS,
  pmsStatusBadge,
  submitPMSChecklist,
} from "../api/pms";
import { todayWIB } from "../api/dailyReport";
import { AdminPageHeader } from "../components/AdminPageHeader";
import { AdminShell } from "../components/AdminShell";
import { AppChrome } from "../components/AppChrome";

type DraftItem = {
  id: string;
  title: string;
  status: "pending" | "done";
  done_on: string;
  notes: string;
};

export function PMSChecklistPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const detail = useQuery({
    queryKey: ["pms", id],
    queryFn: () => fetchPMSChecklist(id),
    enabled: !!me.data && !!id,
  });

  const [draft, setDraft] = useState<DraftItem[]>([]);
  const [formError, setFormError] = useState<string | null>(null);
  const [correcting, setCorrecting] = useState(false);

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (!detail.data) return;
    setCorrecting(false);
    setDraft(
      detail.data.items.map((it) => ({
        id: it.id,
        title: it.title,
        status: it.status === "done" ? "done" : "pending",
        done_on: it.done_on ?? todayWIB(),
        notes: it.notes ?? "",
      })),
    );
  }, [detail.data]);

  const mutation = useMutation({
    mutationFn: () =>
      submitPMSChecklist(
        id,
        draft.map((d) => ({
          id: d.id,
          status: d.status,
          done_on: d.status === "done" ? d.done_on : null,
          notes: d.notes,
        })),
      ),
    onSuccess: async (res) => {
      setFormError(null);
      setCorrecting(false);
      await queryClient.invalidateQueries({ queryKey: ["pms"] });
      await queryClient.invalidateQueries({ queryKey: ["notifications"] });
      if (res.status === "submitted" && me.data?.role !== "admin") {
        navigate("/pms", { replace: true });
      } else {
        await detail.refetch();
      }
    },
    onError: (err) => {
      setFormError(err instanceof ApiError ? err.message : "Gagal menyimpan checklist.");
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

  const submitted = detail.data?.status === "submitted";
  const isAdmin = me.data.role === "admin";
  const readOnly = isAdmin || (submitted && !correcting);
  const body = (
    <>
      {detail.isLoading ? <p className="t-body t-secondary">Memuat…</p> : null}
      {detail.isError ? (
        <p className="field__error" role="alert">
          {detail.error instanceof ApiError ? detail.error.message : "Gagal memuat checklist."}
        </p>
      ) : null}

      {detail.data ? (
        <>
          {isAdmin ? (
            <AdminPageHeader
              eyebrow={`Checklist PMS ${
                detail.data.department === "engine"
                  ? "Engine"
                  : detail.data.department === "deck"
                    ? "Deck"
                    : detail.data.department
              }`}
              title={detail.data.vessel_name}
              description={`Periode ${detail.data.period}`}
              actions={
                <>
                  <span className={pmsStatusBadge(detail.data.status)}>
                    {PMS_STATUS_LABELS[detail.data.status] ?? detail.data.status}
                  </span>
                  <span className="badge badge--info">
                    {draft.filter((d) => d.status === "done").length}/{draft.length} selesai
                  </span>
                </>
              }
            />
          ) : (
            <header className="stack stack--sm">
              <p className="t-caption t-muted">
                Checklist PMS{" "}
                {detail.data.department === "engine"
                  ? "Engine"
                  : detail.data.department === "deck"
                    ? "Deck"
                    : detail.data.department}
              </p>
              <h1 className="t-title-1">{detail.data.vessel_name}</h1>
              <p className="t-subhead t-secondary">Periode {detail.data.period}</p>
              <div className="row row--wrap">
                <span className={pmsStatusBadge(detail.data.status)}>
                  {PMS_STATUS_LABELS[detail.data.status] ?? detail.data.status}
                </span>
                <span className="badge badge--info">
                  {draft.filter((d) => d.status === "done").length}/{draft.length} selesai
                </span>
              </div>
            </header>
          )}

          {formError ? (
            <p className="field__error" role="alert">
              {formError}
            </p>
          ) : null}

          {detail.data.department === "engine" ? (
            <section className="island stack stack--sm">
              <p className="t-caption t-muted">Running hours</p>
              <p className="t-footnote t-secondary">
                Otomatis dari Daily Report
                {detail.data.running_hours?.synced_from
                  ? ` · sumber ${detail.data.running_hours.synced_from}`
                  : " · belum ada laporan dengan RH di periode ini"}
              </p>
              <div className="row row--wrap">
                {(
                  [
                    ["ME/P", detail.data.running_hours?.rh_me_p],
                    ["ME/S", detail.data.running_hours?.rh_me_s],
                    ["AE/P", detail.data.running_hours?.rh_ae_1],
                    ["AE/S", detail.data.running_hours?.rh_ae_2],
                    ["AE/3", detail.data.running_hours?.rh_ae_3],
                  ] as const
                ).map(([label, value]) => (
                  <div key={label} className="field" style={{ flex: "1 1 5.5rem", minWidth: "5.5rem" }}>
                    <span className="field__label">{label}</span>
                    <p className="t-title-3 t-num">{value ?? "-"}</p>
                  </div>
                ))}
              </div>
            </section>
          ) : null}

          <div className="list">
            {draft.map((item, idx) => (
              <div key={item.id} className="list__row list__row--stack">
                <div className="row row--between row--wrap">
                  <div className="stack stack--sm" style={{ flex: 1, minWidth: 0 }}>
                    <span className="t-caption t-muted">No. {idx + 1}</span>
                    <span className="list__title">{item.title}</span>
                  </div>
                  <span className={item.status === "done" ? "badge badge--success" : "badge badge--warning"}>
                    {item.status === "done" ? "Sudah" : "Belum"}
                  </span>
                </div>
                {isAdmin ? (
                  item.status === "done" ? (
                    <div className="stack stack--sm">
                      <p className="t-footnote t-secondary">
                        Tanggal: {item.done_on || "-"}
                        {item.notes ? ` · Catatan: ${item.notes}` : ""}
                      </p>
                    </div>
                  ) : (
                    <p className="t-footnote t-muted">Belum dikerjakan KKM</p>
                  )
                ) : (
                  <>
                    <label className="check">
                      <input
                        type="checkbox"
                        checked={item.status === "done"}
                        disabled={readOnly}
                        onChange={(e) => {
                          const done = e.target.checked;
                          setDraft((prev) =>
                            prev.map((p) =>
                              p.id === item.id
                                ? {
                                    ...p,
                                    status: done ? "done" : "pending",
                                    done_on: done ? p.done_on || todayWIB() : p.done_on,
                                  }
                                : p,
                            ),
                          );
                        }}
                      />
                      <span>Sudah dikerjakan</span>
                    </label>
                    {item.status === "done" ? (
                      <>
                        <div className="field">
                          <label className="field__label" htmlFor={`done-${item.id}`}>
                            Tanggal pengerjaan
                          </label>
                          <input
                            id={`done-${item.id}`}
                            className="input"
                            type="date"
                            value={item.done_on}
                            disabled={readOnly}
                            onChange={(e) =>
                              setDraft((prev) =>
                                prev.map((p) => (p.id === item.id ? { ...p, done_on: e.target.value } : p)),
                              )
                            }
                          />
                        </div>
                        <div className="field">
                          <label className="field__label" htmlFor={`notes-${item.id}`}>
                            Catatan
                          </label>
                          <textarea
                            id={`notes-${item.id}`}
                            className="textarea"
                            value={item.notes}
                            disabled={readOnly}
                            onChange={(e) =>
                              setDraft((prev) =>
                                prev.map((p) => (p.id === item.id ? { ...p, notes: e.target.value } : p)),
                              )
                            }
                          />
                        </div>
                      </>
                    ) : null}
                  </>
                )}
              </div>
            ))}
          </div>

          {me.data.role === "kkm" && submitted && !correcting ? (
            <button type="button" className="btn btn--tinted btn--block" onClick={() => setCorrecting(true)}>
              Koreksi checklist
            </button>
          ) : null}
          {me.data.role === "kkm" && (!submitted || correcting) ? (
            <div className="stack stack--sm">
              {correcting ? (
                <p className="t-footnote t-secondary">Mode koreksi: perubahan akan dicatat di audit.</p>
              ) : null}
              <button
                type="button"
                className="btn btn--block"
                disabled={mutation.isPending}
                onClick={() => mutation.mutate()}
              >
                {mutation.isPending
                  ? "Menyimpan…"
                  : correcting
                    ? "Simpan koreksi"
                    : "Simpan / kirim checklist"}
              </button>
              {correcting ? (
                <button
                  type="button"
                  className="btn btn--plain btn--block"
                  onClick={() => {
                    setCorrecting(false);
                    if (detail.data) {
                      setDraft(
                        detail.data.items.map((it) => ({
                          id: it.id,
                          title: it.title,
                          status: it.status === "done" ? "done" : "pending",
                          done_on: it.done_on ?? todayWIB(),
                          notes: it.notes ?? "",
                        })),
                      );
                    }
                  }}
                >
                  Batal koreksi
                </button>
              ) : null}
            </div>
          ) : null}
        </>
      ) : null}
    </>
  );

  if (me.data.role === "admin") {
    return (
      <AdminShell me={me.data} onLogout={onLogout}>
        {body}
      </AdminShell>
    );
  }
  return (
    <AppChrome me={me.data} onLogout={onLogout}>
      {body}
    </AppChrome>
  );
}
