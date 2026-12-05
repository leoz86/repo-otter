import { Loader2 } from "lucide-react";
import type { ReclaimProgress } from "../../mygo";
import { useI18n } from "../../i18n";

interface Props {
  /** running tells whether a report is being made. */
  running: boolean;
  progress: ReclaimProgress | null;
  onCancel: () => void;
}

/** ReclaimModal is the window that covers the app while the report is
 *  being made, so that nothing else is touched while the work goes on. */
export function ReclaimModal({ running, progress, onCancel }: Props) {
  const { t } = useI18n();
  if (!running) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
      <div className="w-[380px] rounded-xl border border-line bg-panel p-5 shadow-2xl">
        <div className="flex items-center gap-2">
          <h2 className="text-[14px] font-semibold text-ink">{t("reclaimRunning")}</h2>
          <Loader2 size={13} className="animate-spin text-faint" />
          <span className="ml-auto text-[11px] tabular-nums text-faint">
            {t("seconds", { value: (progress ? progress.elapsed / 1000 : 0).toFixed(1) })}
          </span>
        </div>
        <div className="pt-4">
          <div className="flex items-baseline justify-between text-[11px]">
            <span className="font-medium text-ink">
              {progress ? t(phaseKey(progress.phase)) : t("reclaimRunning")}
            </span>
            <span className="tabular-nums text-muted">
              {progress ? `${progress.done} / ${progress.total}` : ""}
            </span>
          </div>
          <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-line">
            <div
              className="h-full animate-pulse rounded-full bg-accent"
              style={{ width: "35%" }}
            />
          </div>
          {progress?.current && (
            <p className="pt-2 truncate text-[11px] text-faint">{progress.current}</p>
          )}
        </div>
        <button
          onClick={onCancel}
          className="mt-5 w-full rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink"
        >
          {t("reclaimCancel")}
        </button>
      </div>
    </div>
  );
}

/** phaseKey gives the key of the text of a phase of the report. */
export function phaseKey(
  phase: string,
): "reclaimPhaseFiles" | "reclaimPhaseCaches" | "reclaimPhaseGit" | "reclaimPhaseCleanable" {
  switch (phase) {
    case "caches":
      return "reclaimPhaseCaches";
    case "git":
      return "reclaimPhaseGit";
    case "cleanable":
      return "reclaimPhaseCleanable";
    default:
      return "reclaimPhaseFiles";
  }
}
