import { describe, expect, test } from "bun:test";
import { mergeScan } from "./scan";

interface Item {
  path: string;
}

const a = (path: string): Item => ({ path });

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
});
