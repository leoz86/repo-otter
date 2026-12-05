import { describe, expect, test } from "bun:test";
import { dedupeProjects, mergeScan } from "./scan";

interface Item {
  path: string;
  version?: number;
}

const a = (path: string, version?: number): Item => ({ path, version });

describe("dedupeProjects", () => {
  test("removes exact, trailing-slash, and Windows drive-case duplicates keeping latest", () => {
    const items = [
      a("/work/api", 1),
      a("/work/api/", 2),
      a("C:\\Code\\Web", 1),
      a("c:/code/web/", 2),
      a("/work/cli", 1),
    ];
    const result = dedupeProjects(items);
    expect(result).toEqual([
      a("/work/api/", 2),
      a("c:/code/web/", 2),
      a("/work/cli", 1),
    ]);
  });
});

describe("mergeScan", () => {
  test("scanning one directory keeps the projects of the other directories", () => {
    const existing = [a("/work/one/web"), a("/work/two/api")];
    const scanned = [a("/work/one/new")];
    const merged = mergeScan(existing, "/work/one", scanned);
    expect(merged.map((p) => p.path)).toEqual(["/work/two/api", "/work/one/new"]);
  });

  test("scanning one directory takes away the projects it had before", () => {
    const existing = [a("/work/one/web"), a("/work/two/api")];
    const merged = mergeScan(existing, "/work/one", []);
    expect(merged.map((p) => p.path)).toEqual(["/work/two/api"]);
  });

  test("scanning every directory replaces the whole list", () => {
    const existing = [a("/work/one/web"), a("/work/two/api")];
    const scanned = [a("/work/one/web2"), a("/work/two/api2")];
    const merged = mergeScan(existing, undefined, scanned);
    expect(merged.map((p) => p.path)).toEqual(["/work/one/web2", "/work/two/api2"]);
  });

  test("a directory that is inside another one is not mixed up with it", () => {
    const existing = [a("/work/one/web"), a("/work/one-two/api")];
    const merged = mergeScan(existing, "/work/one", [a("/work/one/new")]);
    expect(merged.map((p) => p.path)).toEqual(["/work/one-two/api", "/work/one/new"]);
  });

  test("deduplicates overlapping full-scan results and Windows case variants", () => {
    const existing = [a("D:\\Work\\app", 1), a("D:\\Other\\tool", 1)];
    const fullMerged = mergeScan(existing, undefined, [
      a("/work/sub/app", 1),
      a("/work/sub/app", 2),
      a("/work/other", 1),
    ]);
    expect(fullMerged).toEqual([a("/work/sub/app", 2), a("/work/other", 1)]);

    const winMerged = mergeScan(existing, "d:\\work", [a("d:\\work\\app", 2)]);
    expect(winMerged).toEqual([a("D:\\Other\\tool", 1), a("d:\\work\\app", 2)]);
  });
});
