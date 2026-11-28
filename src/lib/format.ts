import { isCallError } from "mygo-runtime";
import type { Translate } from "./i18n";

/** errorMessage turns whatever a call failed with into a line of text. */
export function errorMessage(error: unknown): string {
  if (isCallError(error)) return error.message;
  if (error instanceof Error) return error.message;
  return String(error);
}

/** formatBytes tells a size of a number of bytes in a way a person reads. */
export function formatBytes(bytes: number): string {
  if (!bytes || bytes < 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit += 1;
  }
  const digits = unit === 0 ? 0 : value >= 100 ? 0 : value >= 10 ? 1 : 2;
  return `${value.toFixed(digits)} ${units[unit]}`;
}

/** formatDate tells when a project was last changed. */
export function formatDate(iso: string, t: Translate): string {
  if (!iso) return "—";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "—";
  const now = new Date();
  const days = Math.floor((now.getTime() - date.getTime()) / 86_400_000);
  if (days <= 0) return t("today");
  if (days === 1) return t("yesterday");
  if (days < 30) return t("daysAgo", { count: days });
  if (days < 365) return t("monthsAgo", { count: Math.floor(days / 30) });
  return t("yearsAgo", { count: Math.floor(days / 365) });
}

/** shortPath keeps the last two parts of a path, which is what tells one
 *  project from another. */
export function shortPath(path: string, parts = 2): string {
  const segments = path.split("/").filter(Boolean);
  if (segments.length <= parts) return path;
  return "…/" + segments.slice(-parts).join("/");
}

/** percent tells how much of a whole a part is, for the size bars. */
export function percent(part: number, whole: number): number {
  if (!whole) return 0;
  return Math.min(100, Math.max(0, (part / whole) * 100));
}
