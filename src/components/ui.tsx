import type { ReactNode } from "react";
import clsx from "clsx";
import { formatBytes, percent } from "../lib/format";

/** cx joins class names. */
export function cx(...parts: (string | false | null | undefined)[]): string {
  return clsx(parts);
}

/** Chip is a small label. */
export function Chip({
  children,
  color,
  className,
}: {
  children: ReactNode;
  color?: string;
  className?: string;
}) {
  return (
    <span
      className={cx(
        "inline-flex items-center gap-1 rounded-md border px-1.5 py-px text-[11px] leading-4 whitespace-nowrap",
        !color && "border-line bg-elevated text-muted",
        className,
      )}
      style={color ? { borderColor: `${color}55`, background: `${color}14`, color } : undefined}
    >
      {children}
    </span>
  );
}

/** StackChips shows the technologies of a project. */
export function StackChips({ items, max = 4 }: { items: string[]; max?: number }) {
  if (!items.length) return null;
  const shown = items.slice(0, max);
  const rest = items.length - shown.length;
  return (
    <span className="flex items-center gap-1 overflow-hidden">
      {shown.map((item) => (
        <Chip key={item}>{item}</Chip>
      ))}
      {rest > 0 && <Chip>+{rest}</Chip>}
    </span>
  );
}

/** SizeBar shows how a project's space is divided up. */
export function SizeBar({
  parts,
}: {
  parts: { label: string; value: number; className: string }[];
}) {
  const total = parts.reduce((sum, part) => sum + part.value, 0);
  if (!total) {
    return <div className="h-1.5 w-full rounded-full bg-line" />;
  }
  return (
    <div className="flex h-1.5 w-full overflow-hidden rounded-full bg-line">
      {parts.map((part) =>
        part.value > 0 ? (
          <div
            key={part.label}
            className={part.className}
            style={{ width: `${percent(part.value, total)}%` }}
            title={`${part.label} ${formatBytes(part.value)}`}
          />
        ) : null,
      )}
    </div>
  );
}

/** Label is the title of a part of the interface. The bigger one is used
 *  where the title stands on its own, as in the details of a project. */
export function Label({
  children,
  large,
}: {
  children: ReactNode;
  /** large makes the title a size bigger. */
  large?: boolean;
}) {
  return (
    <div
      className={cx(
        "px-1 pb-1.5 font-semibold tracking-wider text-faint uppercase",
        large ? "text-[12px]" : "text-[10px]",
      )}
    >
      {children}
    </div>
  );
}

/** Field is a line of a list of facts. */
export function Field({
  label,
  children,
  mono,
}: {
  label: string;
  children: ReactNode;
  mono?: boolean;
}) {
  return (
    <div className="flex items-baseline gap-3 py-1">
      <div className="w-20 shrink-0 text-[11px] text-faint">{label}</div>
      <div className={cx("min-w-0 flex-1 break-words text-ink", mono && "font-mono text-[12px]")}>
        {children}
      </div>
    </div>
  );
}
