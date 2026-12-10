import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import {
  fetchChecklistMeta,
  fetchMyReports,
  fetchPreviousRH,
  OPS_LABELS,
  nowTimeWIB,
  submitDailyReport,
  todayWIB,
  type ReportItemInput,
  type SubmitDailyReportInput,
} from "../api/dailyReport";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { fetchVessels } from "../api/vessels";
import { AppChrome } from "../components/AppChrome";
import { VesselPicker } from "../components/VesselPicker";
import { rhFieldHint } from "../lib/dailyRh";
import {
  clearDailyReportDraft,
  loadDailyReportDraft,
  pickDefaultVesselId,
  saveDailyReportDraft,
  setPreferredVesselId,
} from "../lib/prefs";

type MachineStatus = "baik" | "kurang_baik";

function emptyItems(codes: { code: string }[]): ReportItemInput[] {
  return codes.map((c) => ({ code: c.code, value: "baik", remarks: "" }));
}

export function DailyReportFormPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [vesselId, setVesselId] = useState("");
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: !!me.data,
  });
  const checklist = useQuery({
    queryKey: ["checklist-meta", vesselId],
    queryFn: () => fetchChecklistMeta(vesselId),
    enabled: !!me.data && !!vesselId,
  });
  const mine = useQuery({
    queryKey: ["daily-reports", "mine"],
    queryFn: () => fetchMyReports(30),
    enabled: me.data?.role === "kkm",
  });

  const [reportDate, setReportDate] = useState(todayWIB());
  const [checkTime, setCheckTime] = useState(() => nowTimeWIB());
  const [bargeName, setBargeName] = useState("");
  const [inspectorName, setInspectorName] = useState("");
  const [ops, setOps] = useState("bisa_berlayar");
  const [statusMe, setStatusMe] = useState<MachineStatus>("baik");
  const [statusAe, setStatusAe] = useState<MachineStatus>("baik");
  const [statusSteering, setStatusSteering] = useState<MachineStatus>("baik");
  const [remarks, setRemarks] = useState("");
  const [rhValues, setRhValues] = useState<Record<string, string>>({});
  const [items, setItems] = useState<ReportItemInput[]>([]);
  const [formError, setFormError] = useState<string | null>(null);
  const [draftHint, setDraftHint] = useState<string | null>(null);
  const [rhWarnings, setRhWarnings] = useState<string[] | null>(null);
  const [submitSuccess, setSubmitSuccess] = useState<{ message: string; reportId: string } | null>(
    null,
  );
  const draftHydrated = useRef("");
  const rhWarnDialogRef = useRef<HTMLDialogElement>(null);
  const successDialogRef = useRef<HTMLDialogElement>(null);

  const previousRH = useQuery({
    queryKey: ["daily-reports", "previous-rh", vesselId, reportDate],
    queryFn: () => fetchPreviousRH(vesselId, reportDate),
    enabled: !!me.data && !!vesselId && !!reportDate,
  });

  useEffect(() => {
    if (!rhWarnings) return;
    const dialog = rhWarnDialogRef.current;
    if (dialog && !dialog.open) dialog.showModal();
  }, [rhWarnings]);

  useEffect(() => {
    if (!submitSuccess) return;
    const dialog = successDialogRef.current;
    if (dialog && !dialog.open) dialog.showModal();
  }, [submitSuccess]);

  function closeRhWarningDialog() {
    rhWarnDialogRef.current?.close();
  }

  function acknowledgeSubmitSuccess() {
    const reportId = submitSuccess?.reportId;
    successDialogRef.current?.close();
    setSubmitSuccess(null);
    if (reportId) {
      navigate(`/laporan/${reportId}`, { replace: true });
    }
  }

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "admin") {
      navigate("/admin/laporan", { replace: true });
    }
  }, [me.data, navigate]);

  useEffect(() => {
    const list = vessels.data?.items ?? [];
    if (!list.length) return;
    const next = pickDefaultVesselId(list.map((v) => v.id));
    if (!vesselId || !list.some((v) => v.id === vesselId)) {
      setVesselId(next);
      setPreferredVesselId(next);
    }
  }, [vessels.data, vesselId]);

  useEffect(() => {
    if (me.data?.display_name && !inspectorName) {
      setInspectorName(me.data.display_name);
    }
  }, [me.data, inspectorName]);

  useEffect(() => {
    if (!checklist.data?.items.length || !vesselId) return;
    const key = `${vesselId}:${reportDate}`;
    if (draftHydrated.current === key) return;
    draftHydrated.current = key;
    const draft = loadDailyReportDraft(vesselId, reportDate);
    if (draft) {
      setCheckTime(draft.checkTime || nowTimeWIB());
      setBargeName(draft.bargeName);
      setInspectorName(draft.inspectorName || me.data?.display_name || "");
      setOps(draft.ops || "bisa_berlayar");
      setStatusMe((draft.statusMe as MachineStatus) || "baik");
      setStatusAe((draft.statusAe as MachineStatus) || "baik");
      setStatusSteering((draft.statusSteering as MachineStatus) || "baik");
      setRemarks(draft.remarks);
      const loadedRh =
        draft.rhValues ??
        ({
          rh_me_p: (draft as { rhMeP?: string }).rhMeP ?? "",
          rh_me_s: (draft as { rhMeS?: string }).rhMeS ?? "",
          rh_ae_1: (draft as { rhAeP?: string }).rhAeP ?? "",
          rh_ae_2: (draft as { rhAeS?: string }).rhAeS ?? "",
        } as Record<string, string>);
      setRhValues(loadedRh);
      const byCode = new Map(draft.items.map((i) => [i.code, i]));
      setItems(
        checklist.data.items.map((c) => {
          const d = byCode.get(c.code);
          return d
            ? { code: c.code, value: d.value, remarks: d.remarks }
            : { code: c.code, value: "baik", remarks: "" };
        }),
      );
      setDraftHint("Draft lokal dipulihkan. Aman jika sinyal sempat putus.");
    } else {
      setItems(emptyItems(checklist.data.items));
      setDraftHint(null);
    }
  }, [checklist.data, vesselId, reportDate, me.data?.display_name]);

  useEffect(() => {
    if (!vesselId || !reportDate || items.length === 0) return;
    const t = window.setTimeout(() => {
      saveDailyReportDraft({
        vesselId,
        reportDate,
        checkTime,
        bargeName,
        inspectorName,
        ops,
        statusMe,
        statusAe,
        statusSteering,
        remarks,
        rhValues,
        items,
      });
    }, 400);
    return () => window.clearTimeout(t);
  }, [
    vesselId,
    reportDate,
    checkTime,
    bargeName,
    inspectorName,
    ops,
    statusMe,
    statusAe,
    statusSteering,
    remarks,
    rhValues,
    items,
  ]);

  const activeRhFields = useMemo(() => {
    const fields = checklist.data?.rh_fields ?? [];
    if (fields.length) return [...fields].sort((a, b) => a.order - b.order);
    return [
      { field_key: "rh_me_p", label: "ME/P", order: 1 },
      { field_key: "rh_me_s", label: "ME/S", order: 2 },
      { field_key: "rh_ae_1", label: "AE No.1", order: 3 },
      { field_key: "rh_ae_2", label: "AE No.2", order: 4 },
    ];
  }, [checklist.data?.rh_fields]);

  const rhHintsByKey = useMemo(() => {
    const prev = previousRH.data?.previous;
    const map = new Map<string, ReturnType<typeof rhFieldHint>>();
    for (const f of activeRhFields) {
      map.set(
        f.field_key,
        rhFieldHint(f.field_key, f.label, rhValues[f.field_key] ?? "", reportDate, prev),
      );
    }
    return map;
  }, [activeRhFields, previousRH.data?.previous, rhValues, reportDate]);

  const existingToday = useMemo(() => {
    if (!mine.data || !vesselId) return null;
    return mine.data.items.find((r) => r.vessel_id === vesselId && r.report_date === reportDate) ?? null;
  }, [mine.data, vesselId, reportDate]);

  const mutation = useMutation({
    mutationFn: (body: SubmitDailyReportInput) => submitDailyReport(body),
    onSuccess: async (detail) => {
      setFormError(null);
      setRhWarnings(null);
      clearDailyReportDraft(vesselId, reportDate);
      setDraftHint(null);
      await queryClient.invalidateQueries({ queryKey: ["daily-reports"] });
      await queryClient.invalidateQueries({ queryKey: ["notifications"] });
      setSubmitSuccess({
        message: existingToday
          ? "Laporan harian berhasil diperbarui."
          : "Form harian sudah berhasil dikirim.",
        reportId: detail.id,
      });
    },
    onError: (err) => {
      setSubmitSuccess(null);
      if (err instanceof ApiError && err.code === "rh_warnings") {
        setRhWarnings(err.details.length ? err.details : [err.message]);
        setFormError(null);
        return;
      }
      setRhWarnings(null);
      setFormError(err instanceof ApiError ? err.message : "Gagal mengirim laporan.");
    },
  });

  function rhPayloadValue(key: string): string | null {
    const active = activeRhFields.some((f) => f.field_key === key);
    if (!active) return null;
    return (rhValues[key] ?? "").trim() || null;
  }

  function buildPayload(confirmRH: boolean): SubmitDailyReportInput {
    return {
      vessel_id: vesselId,
      report_date: reportDate,
      inspector_name: inspectorName.trim(),
      check_time: checkTime.trim(),
      barge_name: bargeName.trim(),
      operational_status: ops,
      status_me: statusMe,
      status_ae: statusAe,
      status_steering: statusSteering,
      remarks: remarks.trim(),
      rh_me_p: rhPayloadValue("rh_me_p"),
      rh_me_s: rhPayloadValue("rh_me_s"),
      rh_ae_1: rhPayloadValue("rh_ae_1"),
      rh_ae_2: rhPayloadValue("rh_ae_2"),
      rh_ae_3: rhPayloadValue("rh_ae_3"),
      items,
      confirm_rh_warnings: confirmRH || undefined,
    };
  }

  function updateItem(code: string, patch: Partial<ReportItemInput>) {
    setItems((prev) => prev.map((it) => (it.code === code ? { ...it, ...patch } : it)));
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);
    setSubmitSuccess(null);
    setRhWarnings(null);
    if (!vesselId) {
      setFormError("Nama tugboat wajib dipilih.");
      return;
    }
    if (!inspectorName.trim()) {
      setFormError("Nama pemeriksa (KKM) wajib diisi.");
      return;
    }
    for (const it of items) {
      if (it.value === "kurang_baik" && !it.remarks.trim()) {
        const label = checklist.data?.items.find((c) => c.code === it.code)?.label ?? it.code;
        setFormError(`Isi keterangan untuk item yang Kurang Baik: ${label}`);
        return;
      }
    }
    mutation.mutate(buildPayload(false));
  }

  function confirmRHAndSubmit() {
    closeRhWarningDialog();
    mutation.mutate(buildPayload(true));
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
          <p className="t-body t-secondary">Memuat…</p>
        </div>
      </main>
    );
  }

  return (
    <AppChrome me={me.data} onLogout={onLogout} withCtaDock>
      <header className="daily-page-header">
        <p>Daily Report · {reportDate}</p>
        <h1>Laporan cek harian</h1>
        <p>
          {existingToday
            ? "Sudah ada laporan untuk tanggal ini. Kirim ulang akan memperbarui."
            : "Isi kondisi kapal, checklist pemeriksaan, dan running hours."}
        </p>
      </header>

      <form id="daily-report-form" className="daily-form" onSubmit={onSubmit} noValidate>
        {formError ? (
          <p className="field__error" role="alert">
            {formError}
          </p>
        ) : null}
        {draftHint ? (
          <p className="daily-draft-hint" role="status">
            {draftHint}
          </p>
        ) : null}

        <section className="daily-form-card daily-form-meta">
          <div className="daily-section-heading">
            <div>
              <p>Informasi laporan</p>
              <h2>Kapal dan pemeriksa</h2>
            </div>
          </div>
          <VesselPicker
            vessels={vessels.data?.items ?? []}
            value={vesselId}
            label="Nama tugboat"
            onChange={(id) => {
              setVesselId(id);
              setPreferredVesselId(id);
              draftHydrated.current = "";
            }}
          />
          <div className="daily-form-grid">
            <div className="field daily-field--wide">
              <label className="field__label" htmlFor="barge">
                Nama tongkang
              </label>
              <input
                id="barge"
                className="input"
                placeholder="mis. BG.AZAMARA 3032"
                value={bargeName}
                onChange={(e) => setBargeName(e.target.value)}
              />
            </div>
            <div className="field">
              <label className="field__label" htmlFor="report_date">
                Tanggal
              </label>
              <input
                id="report_date"
                className="input"
                type="date"
                value={reportDate}
                onChange={(e) => setReportDate(e.target.value)}
                required
              />
            </div>
            <div className="field">
              <label className="field__label" htmlFor="check_time">
                Jam pengecekan
              </label>
              <input
                id="check_time"
                className="input"
                type="time"
                value={checkTime}
                onChange={(e) => setCheckTime(e.target.value)}
              />
            </div>
            <div className="field daily-field--wide">
              <label className="field__label" htmlFor="inspector">
                Pemeriksa (Chief Engineer / KKM)
              </label>
              <input
                id="inspector"
                className="input"
                value={inspectorName}
                onChange={(e) => setInspectorName(e.target.value)}
                required
              />
            </div>
          </div>
        </section>

        <section className="daily-form-section">
          <div className="daily-section-heading">
            <div>
              <p>Checklist</p>
              <h2>Bagian dicek</h2>
            </div>
            <span>{checklist.data?.items.length ?? 10} item</span>
          </div>
          <div className="list daily-checklist">
            {(checklist.data?.items ?? []).map((def, idx) => {
              const item = items.find((i) => i.code === def.code) ?? {
                code: def.code,
                value: "baik" as const,
                remarks: "",
              };
              return (
                <div key={def.code} className="list__row list__row--stack">
                  <div className="daily-check-title">
                    <span className="daily-check-title__number t-num">{String(idx + 1).padStart(2, "0")}</span>
                    <span>{def.label}</span>
                  </div>
                  <div className="segmented" role="group" aria-label={def.label}>
                    <label>
                      <input
                        type="radio"
                        name={`item-${def.code}`}
                        checked={item.value === "baik"}
                        data-tone="success"
                        onChange={() => updateItem(def.code, { value: "baik", remarks: "" })}
                      />
                      <span>Baik</span>
                    </label>
                    <label>
                      <input
                        type="radio"
                        name={`item-${def.code}`}
                        checked={item.value === "kurang_baik"}
                        data-tone="danger"
                        onChange={() => updateItem(def.code, { value: "kurang_baik" })}
                      />
                      <span>Kurang Baik</span>
                    </label>
                  </div>
                  {item.value === "kurang_baik" ? (
                    <div className="field">
                      <label className="field__label" htmlFor={`remarks-${def.code}`}>
                        Keterangan (wajib)
                      </label>
                      <textarea
                        id={`remarks-${def.code}`}
                        className="textarea"
                        value={item.remarks}
                        onChange={(e) => updateItem(def.code, { remarks: e.target.value })}
                        required
                      />
                    </div>
                  ) : null}
                </div>
              );
            })}
          </div>
        </section>

        <section className="daily-form-card daily-form-section">
          <div className="daily-section-heading">
            <div>
              <p>Status kapal</p>
              <h2>Kondisi operasional</h2>
            </div>
          </div>
          {(
            [
              ["status_me", "Kondisi ME bisa dioperasikan", statusMe, setStatusMe],
              ["status_ae", "Kondisi AE bisa dioperasikan", statusAe, setStatusAe],
              ["status_steering", "Kondisi steering", statusSteering, setStatusSteering],
            ] as const
          ).map(([id, label, value, setValue]) => (
            <div key={id} className="field">
              <span className="field__label">{label}</span>
              <div className="segmented" role="group" aria-label={label}>
                <label>
                  <input
                    type="radio"
                    name={id}
                    checked={value === "baik"}
                    data-tone="success"
                    onChange={() => setValue("baik")}
                  />
                  <span>Baik</span>
                </label>
                <label>
                  <input
                    type="radio"
                    name={id}
                    checked={value === "kurang_baik"}
                    data-tone="danger"
                    onChange={() => setValue("kurang_baik")}
                  />
                  <span>Kurang Baik</span>
                </label>
              </div>
            </div>
          ))}

          <div className="field">
            <label className="field__label" htmlFor="ops">
              Bisa berlayar / tidak bisa
            </label>
            <select id="ops" className="select" value={ops} onChange={(e) => setOps(e.target.value)}>
              {Object.entries(OPS_LABELS).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </div>

          <div className="field">
            <label className="field__label" htmlFor="remarks">
              Keterangan (diisi bila ada tanda-tanda kerusakan)
            </label>
            <textarea
              id="remarks"
              className="textarea"
              value={remarks}
              onChange={(e) => setRemarks(e.target.value)}
            />
          </div>
        </section>

        <section className="daily-form-card daily-form-section">
          <div className="daily-section-heading">
            <div>
              <h2>Running hours</h2>
            </div>
          </div>
          {!previousRH.data?.previous ? (
            <p className="t-footnote t-secondary">Belum ada laporan RH sebelumnya untuk kapal ini.</p>
          ) : null}
          <div className="daily-rh-grid">
            {activeRhFields.map((f) => {
              const hint = rhHintsByKey.get(f.field_key);
              const hasAnomaly = !!hint?.warning;
              return (
                <div key={f.field_key} className="field daily-rh-field">
                  <label className="field__label" htmlFor={f.field_key}>
                    {f.label}
                  </label>
                  {hint?.acuanDate ? (
                    <p className="daily-rh-acuan">
                      {hint.acuanValue != null ? (
                        <>
                          Acuan {hint.acuanDate}:{" "}
                          <span className="t-num daily-rh-acuan__value">{hint.acuanValue}</span>
                        </>
                      ) : (
                        <>Acuan {hint.acuanDate}: belum diisi</>
                      )}
                    </p>
                  ) : null}
                  {hasAnomaly ? (
                    <p id={`${f.field_key}-rh-warn`} className="daily-rh-anomaly" role="alert">
                      {hint!.warning}
                    </p>
                  ) : null}
                  <input
                    id={f.field_key}
                    className="input"
                    inputMode="decimal"
                    aria-invalid={hasAnomaly || undefined}
                    aria-describedby={hasAnomaly ? `${f.field_key}-rh-warn` : undefined}
                    value={rhValues[f.field_key] ?? ""}
                    onChange={(e) =>
                      setRhValues((prev) => ({
                        ...prev,
                        [f.field_key]: e.target.value,
                      }))
                    }
                  />
                </div>
              );
            })}
          </div>
        </section>

      </form>

      <dialog
        ref={rhWarnDialogRef}
        className="modal"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="rh-warn-title"
        onClose={() => setRhWarnings(null)}
        onCancel={(e) => {
          e.preventDefault();
          closeRhWarningDialog();
        }}
      >
        <div className="modal__header">
          <span className="banner__dot" aria-hidden="true" />
          <p className="banner__title" id="rh-warn-title">
            Running hours perlu konfirmasi
          </p>
        </div>
        <div className="modal__body">
          <ul className="daily-warning-list">
            {(rhWarnings ?? []).map((w) => (
              <li key={w}>{w}</li>
            ))}
          </ul>
        </div>
        <div className="modal__actions">
          <button type="button" className="btn btn--tinted" onClick={confirmRHAndSubmit} disabled={mutation.isPending}>
            Tetap kirim
          </button>
          <button type="button" className="btn btn--plain" onClick={closeRhWarningDialog}>
            Perbaiki dulu
          </button>
        </div>
      </dialog>

      <dialog
        ref={successDialogRef}
        className="modal"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="submit-success-title"
        onClose={() => setSubmitSuccess(null)}
        onCancel={(e) => {
          e.preventDefault();
          acknowledgeSubmitSuccess();
        }}
      >
        <div className="modal__header">
          <span className="banner__dot" aria-hidden="true" />
          <p className="banner__title" id="submit-success-title">
            Berhasil
          </p>
        </div>
        <div className="modal__body">
          <p className="t-body">{submitSuccess?.message ?? ""}</p>
        </div>
        <div className="modal__actions">
          <button type="button" className="btn" onClick={acknowledgeSubmitSuccess}>
            Oke
          </button>
        </div>
      </dialog>

      <div className="cta-dock">
        <button type="submit" form="daily-report-form" className="btn" disabled={mutation.isPending}>
          {mutation.isPending ? "Mengirim…" : existingToday ? "Perbarui laporan" : "Kirim laporan"}
        </button>
      </div>
    </AppChrome>
  );
}
