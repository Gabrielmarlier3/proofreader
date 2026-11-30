import { describe, expect, it } from "vitest";
import { applyEdits, planApply, planUndo } from "../src/content/edits";
import { locate, splitLines } from "../src/content/paragraphs";
import type { Issue } from "../src/shared/types";

const issue = (start: number, end: number, original: string, suggestion: string): Issue => ({
  start, end, original, suggestion, kind: "spelling", reason: "r",
});

describe("planApply and planUndo", () => {
  const text = "Ja mandei email\nninguem sabe oque aconteceu, ja";
  const results = new Map([
    ["Ja mandei email", [issue(0, 2, "Ja", "Já")]],
    ["ninguem sabe oque aconteceu, ja", [issue(0, 7, "ninguem", "ninguém"), issue(13, 17, "oque", "o que"), issue(29, 31, "ja", "já")]],
  ]);
  const located = locate(splitLines(text), results, new Set());

  it("applies every issue from the end so the offsets stay right", () => {
    const { edits } = planApply(located);
    expect(edits.map((e) => e.at)).toEqual([45, 29, 16, 0]);
    expect(applyEdits(text, edits)).toBe("Já mandei email\nninguém sabe o que aconteceu, já");
  });

  it("puts the text back exactly", () => {
    const { edits } = planApply(located);
    const fixed = applyEdits(text, edits);
    expect(applyEdits(fixed, planUndo(edits))).toBe(text);
    for (const edit of planUndo(edits)) expect(edit.was).not.toBe(edit.text);
  });

  it("skips an issue that overlaps one before it", () => {
    const overlapping = locate(splitLines("os menino feliz"), new Map([["os menino feliz", [issue(0, 9, "os menino", "os meninos"), issue(3, 9, "menino", "garoto")]]]), new Set());
    const { edits, applied } = planApply(overlapping);
    expect(applied).toHaveLength(1);
    expect(applyEdits("os menino feliz", edits)).toBe("os meninos feliz");
  });
});
