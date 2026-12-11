import { useEffect, useRef } from "react";
import { todayWIB } from "../../api/dailyReport";

function formatTodayWIBLabel(isoDate: string): string {
  const [y, m, d] = isoDate.split("-").map(Number);
  if (!y || !m || !d) return isoDate;
  const dt = new Date(Date.UTC(y, m - 1, d));
  return dt.toLocaleDateString("id-ID", {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  });
}

export type PMSCategorySaveDialogsProps = {
  contextLabel: string;
  checkedCount: number;
  totalCount: number;
  confirmOpen: boolean;
  successMessage: string | null;
  pending: boolean;
  onRequestCloseConfirm: () => void;
  onConfirmSave: () => void;
  onCloseSuccess: () => void;
};

export function PMSCategorySaveDialogs({
  contextLabel,
  checkedCount,
  totalCount,
  confirmOpen,
  successMessage,
  pending,
  onRequestCloseConfirm,
  onConfirmSave,
  onCloseSuccess,
}: PMSCategorySaveDialogsProps) {
  const confirmRef = useRef<HTMLDialogElement>(null);
  const successRef = useRef<HTMLDialogElement>(null);
  const todayLabel = formatTodayWIBLabel(todayWIB());

  useEffect(() => {
    if (!confirmOpen) return;
    const dialog = confirmRef.current;
    if (dialog && !dialog.open) dialog.showModal();
  }, [confirmOpen]);

  useEffect(() => {
    if (!successMessage) return;
    const dialog = successRef.current;
    if (dialog && !dialog.open) dialog.showModal();
  }, [successMessage]);

  function closeConfirm() {
    confirmRef.current?.close();
  }

  function handleConfirm() {
    closeConfirm();
    onConfirmSave();
  }

  function acknowledgeSuccess() {
    successRef.current?.close();
    onCloseSuccess();
  }

  return (
    <>
      <dialog
        ref={confirmRef}
        className="modal"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="pms-save-confirm-title"
        onClose={onRequestCloseConfirm}
        onCancel={(e) => {
          e.preventDefault();
          closeConfirm();
        }}
      >
        <div className="modal__header">
          <span className="banner__dot" aria-hidden="true" />
          <p className="banner__title" id="pms-save-confirm-title">
            Kirim checklist PMS?
          </p>
        </div>
        <div className="modal__body stack stack--sm">
          <p className="t-body">
            <span className="t-secondary">Kategori: </span>
            {contextLabel}
          </p>
          <p className="t-body">
            {checkedCount} dari {totalCount} pekerjaan dicentang. Tanggal pengerjaan dicatat otomatis
            untuk hari ini ({todayLabel}).
          </p>
        </div>
        <div className="modal__actions">
          <button type="button" className="btn" onClick={handleConfirm} disabled={pending}>
            {pending ? "Mengirim…" : "Kirim checklist"}
          </button>
          <button type="button" className="btn btn--plain" onClick={closeConfirm} disabled={pending}>
            Batal
          </button>
        </div>
      </dialog>

      <dialog
        ref={successRef}
        className="modal"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="pms-save-success-title"
        onClose={onCloseSuccess}
        onCancel={(e) => {
          e.preventDefault();
          acknowledgeSuccess();
        }}
      >
        <div className="modal__header">
          <span className="banner__dot" aria-hidden="true" />
          <p className="banner__title" id="pms-save-success-title">
            Berhasil
          </p>
        </div>
        <div className="modal__body">
          <p className="t-body">{successMessage ?? ""}</p>
        </div>
        <div className="modal__actions">
          <button type="button" className="btn" onClick={acknowledgeSuccess}>
            Oke
          </button>
        </div>
      </dialog>
    </>
  );
}