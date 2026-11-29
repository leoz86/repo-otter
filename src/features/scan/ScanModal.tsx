import { Play, X } from "lucide-react";
import type { Root } from "../../mygo";
import { useI18n } from "../../i18n";

interface Props {
  /** pending is the directory that was just added and waits for an answer. */
  pending: Root | null;
  onStart: () => void;
  onClose: () => void;
}

/** ScanModal asks whether the directory that was just added should be
 *  scanned now. The scan itself is told by the bar at the bottom of the
 *  window, so that it does not cover the app. */
export function ScanModal({ pending, onStart, onClose }: Props) {
  const { t } = useI18n();
  if (!pending) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
      <div className="w-[380px] rounded-xl border border-line bg-panel p-4 shadow-2xl">
        <div className="flex items-center gap-2">
          <h2 className="text-[13px] font-semibold text-ink">{t("folderAdded")}</h2>
          <button
            onClick={onClose}
            className="ml-auto rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
          >
            <X size={13} />
          </button>
        </div>
        <div className="mt-2 rounded-lg border border-line px-3 py-2">
          <div className="text-[12px] font-medium text-ink">{pending.name}</div>
          <div className="mt-0.5 truncate font-mono text-[11px] text-faint" title={pending.path}>
            {pending.path}
          </div>
        </div>
        <p className="pt-2 text-[12px] leading-6 text-muted">{t("askScan")}</p>
        <div className="flex gap-2 pt-3">
          <button
            onClick={onStart}
            className="flex items-center gap-1.5 rounded-lg bg-accent px-3 py-1.5 text-[12px] font-medium text-white"
          >
            <Play size={13} />
            {t("scanNow")}
          </button>
          <button
            onClick={onClose}
            className="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink"
          >
            {t("later")}
          </button>
        </div>
      </div>
    </div>
  );
}
