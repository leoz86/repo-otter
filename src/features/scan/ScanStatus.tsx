import { Loader2, RefreshCw, X } from "lucide-react";
import type { ScanProgress } from "../../mygo";
import { useI18n } from "../../i18n";
import { cx } from "../../components/ui";

interface Props {
  /** scanning tells whether a scan is running. */
  scanning: boolean;
  /** progress is how far the scan has come. */
  progress: ScanProgress | null;
  /** scope is the name of the directory being scanned, or none when every
   *  directory is scanned at once. */
  scope: string | null;
  /** done tells that the scan ended, and how. */
  done: string | null;
  onCancel: () => void;
}

/** ScanStatus is the bar at the bottom of the window that says how the
 *  scan is going. It does not cover the app: the scan changes the list as
 *  it goes, and there is no reason to stop the user from looking at it. */
export function ScanStatus({ scanning, progress, scope, done, onCancel }: Props) {
  const { t } = useI18n();
  if (!scanning && !done) return null;

  const ratio = progress && progress.total > 0 ? progress.done / progress.total : 0;

  return (
    <div className="shrink-0 border-t border-line bg-panel">
      <div className="flex h-8 items-center gap-2 px-3 text-[11px]">
        {scanning ? (
          <Loader2 size={12} className="shrink-0 animate-spin text-accent" />
        ) : (
          <RefreshCw size={12} className="shrink-0 text-faint" />
        )}

        <span className={cx("shrink-0 font-medium", scanning ? "text-ink" : "text-muted")}>
          {scanning ? t("scanning") : done}
        </span>

        {scanning && scope && (
          <span className="shrink-0 truncate text-faint" title={scope}>
            {scope}
          </span>
        )}

        {scanning && progress && (
          <>
            <span className="shrink-0 text-faint">{t(phaseKey(progress.phase))}</span>
            <span className="shrink-0 tabular-nums text-muted">
              {progress.phase === "measure"
                ? `${progress.done} / ${progress.total}`
                : t("projectsFound", { count: progress.found })}
            </span>
            {progress.current && (
              <span className="min-w-0 flex-1 truncate text-faint" title={progress.current}>
                {progress.current}
              </span>
            )}
          </>
        )}

        {scanning && (
          <>
            <span className="ml-auto shrink-0 tabular-nums text-faint">
              {t("seconds", { value: (progress ? progress.elapsed / 1000 : 0).toFixed(1) })}
            </span>
            <button
              onClick={onCancel}
              className="flex shrink-0 items-center gap-1 rounded-md border border-line px-1.5 py-0.5 text-muted transition hover:text-ink"
            >
              <X size={10} />
              {t("cancelScan")}
            </button>
          </>
        )}
      </div>

      {/* The line says how far the scan has come. */}
      {scanning && progress && (
        <div className="h-0.5 w-full bg-line">
          <div
            className={cx(
              "h-full bg-accent transition-[width]",
              progress.phase !== "measure" && "animate-pulse",
            )}
            style={{ width: progress.phase === "measure" ? `${Math.round(ratio * 100)}%` : "35%" }}
          />
        </div>
      )}
    </div>
  );
}

/** phaseKey gives the key of the text of a phase of the scan. */
function phaseKey(phase: string): "phaseSearch" | "phaseMeasure" | "phaseSpace" | "phaseDone" {
  switch (phase) {
    case "search":
      return "phaseSearch";
    case "measure":
      return "phaseMeasure";
    case "space":
      return "phaseSpace";
    default:
      return "phaseDone";
  }
}
