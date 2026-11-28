import { useEffect, useRef, useState } from "react";
import { Pin, PinOff, Tags, X } from "lucide-react";
import type { Tag } from "../../mygo";
import { useI18n } from "../../i18n";
import { tagIcon } from "../../lib/icons";

interface Props {
  /** paths are the projects that are picked. */
  paths: string[];
  tags: Tag[];
  onAddTag: (tag: string) => void;
  onRemoveTag: (tag: string) => void;
  onPin: (pinned: boolean) => void;
  onClear: () => void;
}

/** BatchBar is the bar at the bottom of the list, where the work on many
 *  picked projects at once is done. */
export function BatchBar({
  paths,
  tags,
  onAddTag,
  onRemoveTag,
  onPin,
  onClear,
}: Props) {
  const { t } = useI18n();
  const [menu, setMenu] = useState<"add" | "remove" | null>(null);
  // The box of the menu that is open, so that a click outside of it
  // closes the menu.
  const box = useRef<HTMLDivElement | null>(null);

  // The menu closes when the user clicks away or presses escape.
  useEffect(() => {
    if (!menu) return;
    const onDown = (event: MouseEvent) => {
      if (!box.current?.contains(event.target as Node)) setMenu(null);
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setMenu(null);
    };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [menu]);

  if (!paths.length) return null;

  const tagMenu = (kind: "add" | "remove") => (
    <div
      ref={menu === kind ? box : undefined}
      className="relative shrink-0"
    >
      <button
        onClick={() => setMenu(menu === kind ? null : kind)}
        className="flex items-center gap-1 rounded-lg border border-line px-2 py-1 text-[11px] text-muted transition hover:text-ink"
      >
        <Tags size={11} />
        {kind === "add" ? t("batchTag") : t("batchUntag")}
      </button>
      {menu === kind && (
        <div className="absolute bottom-8 left-0 z-50 max-h-64 w-44 overflow-y-auto rounded-lg border border-line bg-panel p-1 shadow-lg">
          {tags.length === 0 ? (
            <div className="px-2 py-1.5 text-[11px] text-faint">{t("batchTagNone")}</div>
          ) : (
            tags.map((tag) => {
              const Icon = tagIcon(tag.icon);
              return (
                <button
                  key={tag.name}
                  onClick={() => {
                    setMenu(null);
                    if (kind === "add") onAddTag(tag.name);
                    else onRemoveTag(tag.name);
                  }}
                  className="flex w-full items-center gap-2 rounded-md px-2 py-1 text-left text-[11px] text-ink transition hover:bg-elevated"
                >
                  <Icon size={11} className="shrink-0" style={{ color: tag.color }} />
                  <span className="truncate">{tag.name}</span>
                </button>
              );
            })
          )}
        </div>
      )}
    </div>
  );

  return (
    <div className="flex shrink-0 items-center gap-2 border-t border-line bg-panel px-3 py-2 text-[11px]">
      <span className="shrink-0 font-medium text-ink">
        {t("batchSelected", { count: paths.length })}
      </span>

      {tagMenu("add")}
      {tagMenu("remove")}

      <button
        onClick={() => onPin(true)}
        title={t("batchPin")}
        className="flex shrink-0 items-center gap-1 rounded-lg border border-line px-2 py-1 text-muted transition hover:text-ink"
      >
        <Pin size={11} />
        {t("batchPin")}
      </button>
      <button
        onClick={() => onPin(false)}
        title={t("batchUnpin")}
        className="flex shrink-0 items-center gap-1 rounded-lg border border-line px-2 py-1 text-muted transition hover:text-ink"
      >
        <PinOff size={11} />
        {t("batchUnpin")}
      </button>

      <button
        onClick={onClear}
        title={t("batchClear")}
        className="ml-auto shrink-0 rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
      >
        <X size={12} />
      </button>
    </div>
  );
}
