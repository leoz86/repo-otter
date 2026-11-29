import { Clock, Layers, Pin, RefreshCw, X, type LucideIcon } from "lucide-react";
import type { StateProgress } from "../../mygo";
import { useI18n } from "../../i18n";
import { cx } from "../../components/ui";

/** ProjectView is how the list of projects is grouped. */
export type ProjectView = "all" | "attention" | "pinned" | "recent";

/** ViewCounts is how many projects are in each group. */
export interface ViewCounts {
  all: number;
  attention: number;
  pinned: number;
  recent: number;
}

interface Props {
  view: ProjectView;
  onView: (view: ProjectView) => void;
  counts: ViewCounts;
  /** checking tells whether the state of the projects is being read. */
  checking: boolean;
  /** progress is how far the reading has come. */
  progress: StateProgress | null;
  /** checkedAt is when the state was read last. */
  checkedAt: string | null;
  onCheck: () => void;
  onCancel: () => void;
}

/** ViewFilters is the row above the list of projects, where the projects
 *  are grouped and the state of them is read. It belongs to the list, not
 *  to the navigation: the navigation says which directory is looked at,
 *  this says how the projects of it are put in order. */
export function ViewFilters({
  view,
  onView,
  counts,
  checking,
  progress,
  checkedAt,
  onCheck,
  onCancel,
}: Props) {
  const { t } = useI18n();

  const chip = (
    key: ProjectView,
    label: string,
    count: number,
    Icon: LucideIcon | typeof AlertIcon,
  ) => (
    <button
      key={key}
      onClick={() => onView(key)}
      className={cx(
        "flex shrink-0 items-center gap-1 rounded-md px-1.5 py-0.5 text-[11px] transition",
        view === key
          ? "bg-accent-soft font-medium text-accent"
          : "text-muted hover:bg-elevated hover:text-ink",
      )}
    >
      <Icon size={11} className="shrink-0" />
      <span className="truncate">{label}</span>
      <span className="shrink-0 tabular-nums opacity-60">{count}</span>
    </button>
  );

  return (
    <div className="shrink-0 border-b border-line">
      <div className="flex items-center gap-1 px-3 py-1.5">
        {chip("all", t("filterAll"), counts.all, Layers)}
        {chip("attention", t("filterAttention"), counts.attention, AlertIcon)}
        {chip("pinned", t("filterPinned"), counts.pinned, Pin)}
        {chip("recent", t("filterRecent"), counts.recent, Clock)}

        <div className="ml-auto shrink-0">
          {checking ? (
            <div className="flex items-center gap-1 text-[11px] text-muted">
              <RefreshCw size={11} className="animate-spin" />
              <span className="tabular-nums">
                {t("checkingStates")} {progress ? `${progress.done}/${progress.total}` : ""}
              </span>
              <button
                onClick={onCancel}
                title={t("statesCancel")}
                className="rounded p-0.5 text-faint transition hover:bg-elevated hover:text-ink"
              >
                <X size={11} />
              </button>
            </div>
          ) : (
            <button
              onClick={onCheck}
              title={checkedAt ? t("stateCheckedAt", { when: checkedAt }) : t("checkStates")}
              className="flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[11px] text-muted transition hover:bg-elevated hover:text-ink"
            >
              <RefreshCw size={11} />
              {t("checkStates")}
            </button>
          )}
        </div>
      </div>

      {/* The reading of the states goes on in the background; a thin line
        *  says how far it has come. */}
      {checking && progress && progress.total > 0 && (
        <div className="h-0.5 w-full bg-line">
          <div
            className="h-full bg-accent transition-[width]"
            style={{ width: `${Math.round((progress.done / progress.total) * 100)}%` }}
          />
        </div>
      )}
    </div>
  );
}

/** AlertIcon is the sign of a project that has work waiting in it. */
function AlertIcon({ size, className }: { size?: number; className?: string }) {
  return (
    <svg
      width={size ?? 12}
      height={size ?? 12}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
      aria-hidden
    >
      <path d="M12 9v4" />
      <path d="M12 17h.01" />
      <path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
    </svg>
  );
}
