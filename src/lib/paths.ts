/** Paths come from the machine that scanned them: Windows writes them with
 *  backslashes, the others with slashes. The comparisons that ask whether
 *  a project is inside a directory have to look at both the same way. */

/** slashes turns a path into one with only forward slashes, and without
 *  the trailing ones. */
function slashes(path: string): string {
  return path.replace(/\\/g, "/").replace(/\/+$/, "");
}

/** underDir tells whether a path is a directory itself, or is inside it.
 *  The directory may be written with either kind of slash. */
export function underDir(path: string, dir: string): boolean {
  const p = slashes(path);
  const d = slashes(dir);
  if (d === "") return true;
  return p === d || p.startsWith(`${d}/`);
}
