import { Clock, Layers, Pin, type LucideIcon } from "lucide-react";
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
}

/** ViewFilters is the group of projects at the head of the list. It belongs
 *  to the list, not to the navigation: the navigation says which directory
 *  is looked at, this says how the projects of it are put in order. */
export function ViewFilters({ view, onView, counts }: Props) {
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
    <div className="flex min-w-0 flex-1 items-center gap-1">
      {chip("all", t("filterAll"), counts.all, Layers)}
      {chip("attention", t("filterAttention"), counts.attention, AlertIcon)}
      {chip("pinned", t("filterPinned"), counts.pinned, Pin)}
      {chip("recent", t("filterRecent"), counts.recent, Clock)}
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
