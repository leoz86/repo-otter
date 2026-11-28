import { FolderSearch, Loader2, Play, X } from "lucide-react";
import type { Root, ScanProgress } from "../../mygo";
import { useI18n } from "../../i18n";
import { percent } from "../../lib/format";

interface Props {
  /** pending is the directory that was just added and waits for an answer. */
  pending: Root | null;
  progress: ScanProgress | null;
  scanning: boolean;
  onStart: () => void;
  onCancel: () => void;
  onClose: () => void;
}

/** ScanModal is the window that covers the app while a scan runs, so that
 *  nothing else is touched while the work is going on. */
export function ScanModal({
  pending,
  progress,
  scanning,
  onStart,
  onCancel,
  onClose,
}: Props) {
  const { t } = useI18n();
  if (!pending && !scanning) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
      <div className="w-[420px] rounded-xl border border-line bg-panel p-5 shadow-2xl">
        {pending ? (
          <>
            <div className="flex items-center gap-2">
              <h2 className="text-[14px] font-semibold text-ink">{t("folderAdded")}</h2>
              <button
                onClick={onClose}
                className="ml-auto rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
              >
                <X size={13} />
              </button>
            </div>
            <div className="mt-3 rounded-lg border border-line px-3 py-2">
              <div className="text-[13px] font-medium text-ink">{pending.name}</div>
              <div
                className="mt-0.5 truncate font-mono text-[11px] text-faint"
                title={pending.path}
              >
                {pending.path}
              </div>
            </div>
            <p className="pt-3 text-[12px] leading-6 text-muted">{t("askScan")}</p>
            <div className="flex gap-2 pt-4">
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
          </>
        ) : (
          <ScanBody progress={progress} onCancel={onCancel} />
        )}
      </div>
    </div>
  );
}

/** ScanBody is the progress of the scan that runs. */
function ScanBody({
  progress,
  onCancel,
}: {
  progress: ScanProgress | null;
  onCancel: () => void;
}) {
  const { t } = useI18n();
  const ratio = progress && progress.total > 0 ? percent(progress.done, progress.total) : 0;
  return (
    <>
      <div className="flex items-center gap-2">
        <h2 className="text-[14px] font-semibold text-ink">{t("scanning")}</h2>
        <Loader2 size={13} className="animate-spin text-faint" />
        <span className="ml-auto text-[11px] tabular-nums text-faint">
          {t("seconds", { value: (progress ? progress.elapsed / 1000 : 0).toFixed(1) })}
        </span>
      </div>

      {progress?.rootName && (
        <div className="mt-3 rounded-lg border border-line px-3 py-2">
          <div className="flex items-center gap-2">
            <FolderSearch size={13} className="shrink-0 text-faint" />
            <span className="truncate text-[13px] font-medium text-ink">
              {progress.rootName}
            </span>
          </div>
          <div className="mt-0.5 truncate font-mono text-[11px] text-faint">
            {progress.root}
          </div>
        </div>
      )}

      <div className="pt-4">
        <div className="flex items-baseline justify-between text-[11px]">
          <span className="font-medium text-ink">
            {progress ? t(phaseKey(progress.phase)) : t("scanning")}
          </span>
          <span className="tabular-nums text-muted">
            {progress?.phase === "measure"
              ? `${progress.done} / ${progress.total}`
              : progress
                ? t("projectsFound", { count: progress.found })
                : ""}
          </span>
        </div>
        <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-line">
          <div
            className={
              progress?.phase === "measure"
                ? "h-full rounded-full bg-accent"
                : "h-full animate-pulse rounded-full bg-accent"
            }
            style={{ width: progress?.phase === "measure" ? `${ratio}%` : "35%" }}
          />
        </div>
      </div>

      <div className="mt-4 space-y-1.5 text-[11px]">
        {progress && (
          <>
            <Line
              label={t("dirsLooked")}
              value={`${progress.dirs.toLocaleString()}`}
            />
            <Line label={t("projectsFound")} value={`${progress.found}`} />
            <Line
              label={t("currentFolder")}
              value={
                progress.rootFound
                  ? `${progress.rootFound} · ${progress.rootDone}`
                  : "—"
              }
            />
            <Line label={t("measuring")} value={progress.current || "—"} />
          </>
        )}
      </div>

      <button
        onClick={onCancel}
        className="mt-5 w-full rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink"
      >
        {t("cancelScan")}
      </button>
    </>
  );
}

/** Line is one fact of the scan. */
function Line({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-baseline gap-3">
      <span className="w-16 shrink-0 text-faint">{label}</span>
      <span className="min-w-0 flex-1 truncate text-ink">{value}</span>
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
