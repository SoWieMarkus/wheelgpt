import { useEffect, useRef, useState } from "react";
import { useI18n } from "../i18n";
import { ErrorNotice } from "./ui";

/** Asks for the channel's login before all of its data is deleted. */
export function DeleteChannelDialog({
  title,
  intro,
  login,
  pending,
  error,
  onDelete,
  onClose,
}: {
  title: string;
  intro?: string;
  login: string;
  pending: boolean;
  error: Error | null;
  onDelete: () => void;
  onClose: () => void;
}) {
  const [confirmText, setConfirmText] = useState("");
  const { t } = useI18n();
  const ref = useRef<HTMLDialogElement>(null);

  // Modal: dims the page, traps focus, Escape fires "close". Unmounting removes it.
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!dialog.open) dialog.showModal();
    // a click on the backdrop lands on the dialog element itself
    const onBackdrop = (e: MouseEvent) => {
      if (e.target === dialog) dialog.close();
    };
    dialog.addEventListener("click", onBackdrop);
    return () => dialog.removeEventListener("click", onBackdrop);
  }, []);

  return (
    <dialog ref={ref} className="dialog" aria-labelledby="delete-title" onClose={onClose}>
      <div className="dialog__body">
        <h2 id="delete-title" className="dialog__title">
          {title}
        </h2>
        {intro && <p>{intro}</p>}
        <form
          onSubmit={(e) => {
            e.preventDefault();
            onDelete();
          }}
        >
          <label className="dialog__label" htmlFor="confirm-delete">
            {t.dashboard.typeToConfirm(<strong>{login}</strong>)}
          </label>
          <div className="row">
            <input
              id="confirm-delete"
              value={confirmText}
              onChange={(e) => setConfirmText(e.currentTarget.value)}
              autoComplete="off"
              autoFocus
            />
            <button
              type="submit"
              className="button button--danger"
              disabled={confirmText !== login || pending}
            >
              {t.dashboard.deleteAll}
            </button>
            <button type="button" className="button button--secondary" onClick={onClose}>
              {t.ui.cancel}
            </button>
          </div>
        </form>
        {error && <ErrorNotice error={error} />}
      </div>
    </dialog>
  );
}
