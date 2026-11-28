import { AlertTriangle } from "lucide-react";
import type { Root } from "../../mygo";
import { useI18n } from "../../i18n";

interface Props {
  title: string;
  message: string;
  detail?: string;
  confirmLabel: string;
  cancelLabel: string;
  onConfirm: () => void;
  onCancel: () => void;
}

/** ConfirmModal asks the user to be sure before something is thrown away. */
export function ConfirmModal({
  title,
  message,
  detail,
  confirmLabel,
  cancelLabel,
  onConfirm,
  onCancel,
}: Props) {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
      <div className="w-[380px] rounded-xl border border-line bg-panel p-5 shadow-2xl">
        <div className="flex items-start gap-2.5">
          <AlertTriangle size={16} className="mt-0.5 shrink-0 text-amber-500" />
          <h2 className="text-[14px] font-semibold text-ink">{title}</h2>
        </div>
        <p className="pt-2 pl-6 text-[12px] leading-6 text-muted">{message}</p>
        {detail && (
          <div className="pt-2 pl-6 font-mono text-[11px] break-all text-faint">{detail}</div>
        )}
        <div className="flex justify-end gap-2 pt-5">
          <button
            onClick={onCancel}
            className="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink"
          >
            {cancelLabel}
          </button>
          <button
            onClick={onConfirm}
            className="rounded-lg bg-danger px-3 py-1.5 text-[12px] font-medium text-white"
          >
            {confirmLabel}
          </button>
        </div>
      </div>
    </div>
  );
}

/** RemoveFolderModal asks whether a folder should be taken out of the scan. */
export function RemoveFolderModal({
  root,
  onConfirm,
  onCancel,
}: {
  root: Root;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  const { t } = useI18n();
  return (
    <ConfirmModal
      title={t("confirmDeleteTitle")}
      message={t("confirmDeleteMessage")}
      detail={root.path}
      confirmLabel={t("confirmDelete")}
      cancelLabel={t("cancel")}
      onConfirm={onConfirm}
      onCancel={onCancel}
    />
  );
}
