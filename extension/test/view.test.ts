import { describe, expect, it } from "vitest";
import { locate, splitLines } from "../src/content/paragraphs";
import { listView, nextBadge } from "../src/content/view";
import type { Issue, Kind } from "../src/shared/types";

const issue = (start: number, end: number, original: string, suggestion: string, kind: Kind): Issue => ({
  start, end, original, suggestion, kind, reason: "r",
});

const line = "Ja mandei email, mais ninguem respondeu";
const located = locate(splitLines(line), new Map([[line, [
  issue(0, 2, "Ja", "Já", "spelling"),
  issue(17, 21, "mais", "mas", "grammar"),
  issue(22, 29, "ninguem", "ninguém", "spelling"),
]]]), new Set());
const done = { checked: 1, total: 1, checking: false };

describe("listView", () => {
  it("counts the issues and offers a filter for each kind present", () => {
    const view = listView(located, "all", done, null);
    if (view.kind !== "list") throw new Error(view.kind);
    expect(view.title).toBe("3 correções");
    expect(view.chips.map((c) => [c.label, c.count, c.pressed])).toEqual([["Todas", 3, true], ["Ortografia", 2, false], ["Gramática", 1, false]]);
    expect(view.applyLabel).toBe("Aplicar todas");
    expect(view.rows[1]).toMatchObject({ before: "Ja mandei email, ", after: " ninguem respondeu", word: null });
    expect(view.rows[2]!.word).toBe("ninguem");
  });

  it("applies only the kind picked, and falls back to all once that kind is gone", () => {
    const view = listView(located, "spelling", done, null);
    if (view.kind !== "list") throw new Error(view.kind);
    expect(view.rows.map((r) => r.issue.original)).toEqual(["Ja", "ninguem"]);
    expect(view.applyLabel).toBe("Aplicar 2 de ortografia");
    const left = listView(located.filter((i) => i.kind === "grammar"), "spelling", done, null);
    expect(left.kind === "list" && left.filter).toBe("all");
  });

  it("shows the progress of a text still being checked", () => {
    const view = listView(located.slice(0, 1), "all", { checked: 3, total: 7, checking: true }, null);
    if (view.kind !== "list") throw new Error(view.kind);
    expect(view.title).toBe("1 correção até agora");
    expect(view.progress).toBe("Corrigindo… 3 de 7 frases");
    expect(view.applyLabel).toBe("Aplicar a encontrada");
  });

  it("says when the field is clean, and why checking stopped", () => {
    expect(listView([], "all", { checked: 7, total: 7, checking: false }, null)).toMatchObject({ kind: "empty", title: "Tudo certo neste campo", text: "Nenhum erro nas 7 frases. A correção continua enquanto você digita." });
    expect(listView([], "all", done, { error: "offline", message: "O servidor não respondeu." })).toMatchObject({ kind: "error", title: "O servidor está fora de alcance" });
    expect(listView(located, "all", done, { error: "offline", message: "x" }).kind).toBe("list");
  });
});

describe("nextBadge", () => {
  const nothing = { kind: "count", count: 0 } as const;

  it("shows a check when a check of the whole field finds nothing", () => {
    expect(nextBadge(nothing, 0, 1, null, 1, 2)).toEqual({ kind: "checking" });
    expect(nextBadge({ kind: "checking" }, 0, 0, null, 2, 2)).toEqual({ kind: "clean" });
    expect(nextBadge({ kind: "clean" }, 0, 0, null, 2, 2)).toEqual({ kind: "clean" });
  });

  it("shows a check when the last error is fixed", () => {
    expect(nextBadge({ kind: "count", count: 1 }, 0, 0, null, 2, 2)).toEqual({ kind: "clean" });
  });

  it("shows nothing while typing or when nothing was checked", () => {
    expect(nextBadge(nothing, 0, 0, null, 2, 2)).toEqual(nothing);
    expect(nextBadge({ kind: "clean" }, 0, 0, null, 1, 2)).toEqual(nothing);
    expect(nextBadge({ kind: "checking" }, 0, 0, null, 0, 0)).toEqual(nothing);
  });

  it("shows a failure instead of a check, and the count while errors are known", () => {
    expect(nextBadge({ kind: "checking" }, 0, 0, { message: "offline" }, 1, 2)).toEqual({ kind: "error", message: "offline" });
    expect(nextBadge({ kind: "checking" }, 2, 1, null, 1, 2)).toEqual({ kind: "count", count: 2 });
  });
});

