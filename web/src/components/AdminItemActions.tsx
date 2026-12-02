function IconEdit() {
  return (
    <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
      <path d="M12 20H21" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
      <path
        d="M16.5 3.5a2.12 2.12 0 0 1 3 3L8 18l-4 1 1-4L16.5 3.5Z"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}

function IconTrash() {
  return (
    <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
      <path d="M4.5 7H19.5" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
      <path
        d="M10 3.5H14L15 5H9L10 3.5Z"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path
        d="M6.5 7L7.3 19.5H16.7L17.5 7"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path d="M10 10.5V16M14 10.5V16" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
    </svg>
  );
}

function IconChevronUp() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path fill="currentColor" d="M12 7.8 6.2 13.6 7.6 15l4.4-4.4 4.4 4.4 1.4-1.4L12 7.8Z" />
    </svg>
  );
}

function IconChevronDown() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path fill="currentColor" d="M12 16.2 6.2 10.4 7.6 9l4.4 4.4L16.4 9l1.4 1.4L12 16.2Z" />
    </svg>
  );
}

function EditDeleteIconButtons({
  label,
  onEdit,
  onDelete,
  deleteDisabled,
  deleteLabel = "Hapus",
}: {
  label: string;
  onEdit: () => void;
  onDelete: () => void;
  deleteDisabled?: boolean;
  deleteLabel?: string;
}) {
  return (
    <>
      <button type="button" className="icon-btn" onClick={onEdit} aria-label={`Edit: ${label}`}>
        <IconEdit />
      </button>
      <button
        type="button"
        className="icon-btn icon-btn--danger"
        onClick={onDelete}
        disabled={deleteDisabled}
        aria-label={`${deleteLabel}: ${label}`}
      >
        <IconTrash />
      </button>
    </>
  );
}

export function AdminEditDeleteButtons({
  label,
  onEdit,
  onDelete,
  deleteDisabled,
  deleteLabel = "Hapus",
}: {
  label: string;
  onEdit: () => void;
  onDelete: () => void;
  deleteDisabled?: boolean;
  deleteLabel?: string;
}) {
  return (
    <div className="admin-row-actions">
      <EditDeleteIconButtons
        label={label}
        onEdit={onEdit}
        onDelete={onDelete}
        deleteDisabled={deleteDisabled}
        deleteLabel={deleteLabel}
      />
    </div>
  );
}

export function AdminItemActionButtons({
  idx,
  total,
  label,
  onEdit,
  onDelete,
  onMoveUp,
  onMoveDown,
  hideDelete,
}: {
  idx: number;
  total: number;
  label: string;
  onEdit: () => void;
  onDelete: () => void;
  onMoveUp: () => void;
  onMoveDown: () => void;
  hideDelete?: boolean;
}) {
  return (
    <div className="admin-row-actions">
      {hideDelete ? (
        <button type="button" className="icon-btn" onClick={onEdit} aria-label={`Edit: ${label || `item ${idx + 1}`}`}>
          <IconEdit />
        </button>
      ) : (
        <EditDeleteIconButtons
          label={label || `item ${idx + 1}`}
          onEdit={onEdit}
          onDelete={onDelete}
          deleteLabel={`Hapus item ${idx + 1}`}
        />
      )}
      <button
        type="button"
        className="icon-btn"
        disabled={idx === 0}
        onClick={onMoveUp}
        aria-label={`Naikkan item ${idx + 1}`}
      >
        <IconChevronUp />
      </button>
      <button
        type="button"
        className="icon-btn"
        disabled={idx === total - 1}
        onClick={onMoveDown}
        aria-label={`Turunkan item ${idx + 1}`}
      >
        <IconChevronDown />
      </button>
    </div>
  );
}