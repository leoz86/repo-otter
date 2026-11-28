import { useEffect, useRef, useState, type ReactNode } from "react";
import { Check, ChevronDown } from "lucide-react";
import { cx } from "./ui";

export interface SelectOption {
  value: string;
  label: string;
  /** icon is shown before the text. */
  icon?: ReactNode;
  /** color is the color of the icon. */
  color?: string;
}

interface Props {
  value: string;
  options: SelectOption[];
  onChange: (value: string) => void;
  /** placeholder is shown when there is nothing to pick yet. */
  placeholder?: string;
  className?: string;
  /** menuAlign says which side the menu opens on. */
  menuAlign?: "left" | "right";
}

/** Select is the drop-down the app uses everywhere, so that every list of
 *  choices looks the same. */
export function Select({
  value,
  options,
  onChange,
  placeholder,
  className,
  menuAlign = "left",
}: Props) {
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement | null>(null);

  // The menu closes when the user clicks away or presses escape.
  useEffect(() => {
    if (!open) return;
    const onDown = (event: MouseEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const current = options.find((option) => option.value === value);

  return (
    <div className={cx("relative", className)} ref={box}>
      <button
        type="button"
        onClick={() => setOpen((value) => !value)}
        aria-haspopup="listbox"
        aria-expanded={open}
        className="flex w-full items-center gap-2 rounded-md border border-line bg-panel px-2 py-1 text-left text-[12px] text-ink transition hover:border-line-strong"
      >
        {current?.icon && (
          <span
            className="shrink-0"
            style={current.color ? { color: current.color } : undefined}
          >
            {current.icon}
          </span>
        )}
        <span className={cx("min-w-0 flex-1 truncate", current ? "" : "text-faint")}>
          {current?.label ?? placeholder ?? ""}
        </span>
        <ChevronDown size={12} className="shrink-0 text-faint" />
      </button>

      {open && (
        <div
          role="listbox"
          className={cx(
            "absolute top-8 z-50 max-h-64 w-full min-w-[11rem] overflow-y-auto rounded-lg border border-line bg-panel p-1 shadow-lg",
            menuAlign === "right" ? "right-0" : "left-0",
          )}
        >
          {options.map((option) => (
            <button
              key={option.value}
              role="option"
              aria-selected={option.value === value}
              onClick={() => {
                onChange(option.value);
                setOpen(false);
              }}
              className={cx(
                "flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-[12px] transition",
                option.value === value
                  ? "bg-accent-soft text-ink"
                  : "text-ink hover:bg-elevated",
              )}
            >
              {option.icon && (
                <span
                  className="shrink-0"
                  style={option.color ? { color: option.color } : undefined}
                >
                  {option.icon}
                </span>
              )}
              <span className="min-w-0 flex-1 truncate text-left">{option.label}</span>
              {option.value === value && <Check size={12} className="shrink-0 text-accent" />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
