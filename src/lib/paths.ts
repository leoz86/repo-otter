/** Paths come from the machine that scanned them: Windows writes them with
 *  backslashes, the others with slashes. The comparisons that ask whether
 *  a project is inside a directory have to look at both the same way. */

const WINDOWS_DRIVE_RE = /^[A-Za-z]:(?:\/|$)/;

/** slashes turns a path into one with only forward slashes, and without
 *  the trailing ones. */
function slashes(path: string): string {
  return path.replace(/\\/g, "/").replace(/\/+$/, "");
}

/** normalizePathKey returns a normalized key for comparing or deduplicating
 *  paths across slash styles, trailing slashes, and Windows drive casing. */
export function normalizePathKey(path: string): string {
  const s = slashes(path);
  return WINDOWS_DRIVE_RE.test(s) ? s.toLowerCase() : s;
}

/** underDir tells whether a path is a directory itself, or is inside it.
 *  The directory may be written with either kind of slash. */
export function underDir(path: string, dir: string): boolean {
  const p = normalizePathKey(path);
  const d = normalizePathKey(dir);
  if (d === "") return true;
  return p === d || p.startsWith(`${d}/`);
}
