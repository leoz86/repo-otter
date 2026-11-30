/** The projects of the list, and how a scan changes them. */

import { underDir } from "./paths";

/** Scanned is a project that a scan found. Only the path is needed to put
 * the results of a scan among the projects that are already there. */
export interface Scanned {
  path: string;
}

/** mergeScan puts the results of a scan into the projects that are already
 * there. Only the projects of the directory that was scanned are replaced:
 * the other directories keep what they had, for they were not looked at
 * again. When every directory was scanned, the results are the whole list.
 *
 * The directory may be none, when every directory is scanned at once. */
export function mergeScan<T extends Scanned>(
  existing: T[],
  root: string | undefined,
  scanned: T[],
): T[] {
  if (!root) {
    return scanned;
  }
  const others = existing.filter((p) => !underDir(p.path, root));
  return [...others, ...scanned];
}
