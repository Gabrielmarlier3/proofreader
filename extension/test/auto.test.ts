import { describe, expect, it } from "vitest";
import { pairOf, pickAutoFixes, settle, takeBack, type AutoMemory } from "../src/content/auto";
import { applyEdits, planApply } from "../src/content/edits";
import { locate, splitSentences } from "../src/content/paragraphs";
import type { Issue, Kind } from "../src/shared/types";

const issue = (start: number, end: number, original: string, suggestion: string, kind: Kind = "spelling"): Issue => ({
  start, end, original, suggestion, kind, reason: "r",
});

const text = "A gente fomos ver oque voce quer.";
const fomos = issue(8, 13, "fomos", "foi", "grammar");
const oque = issue(18, 22, "oque", "o que");
const voce = issue(23, 27, "voce", "você");

function memory(): AutoMemory {
  return { results: new Map([[text, [fomos, oque, voce]]]), fixed: new Map(), ignored: new Set(), initial: new Set(), done: new Set(), declined: new Set() };
}

const issuesOf = (m: AutoMemory, now: string) => locate(splitSentences(now), m.results, m.ignored);
const marksOf = (m: AutoMemory, now: string) => locate(splitSentences(now), m.fixed, new Set()).sort((a, b) => a.at - b.at);

// Makes the automatic fixes of a text the way the content script does and returns the text after them.
function fixOnItsOwn(m: AutoMemory, now: string, caret = now.length): string {
  const { apply } = pickAutoFixes(issuesOf(m, now), caret, m);
  const { edits, applied } = planApply(apply);
  settle(m, applied, true);
  return applyEdits(now, edits);
}

describe("pickAutoFixes", () => {
  it("takes only spelling fixes", () => {
    const { apply } = pickAutoFixes(issuesOf(memory(), text), text.length, memory());
    expect(apply.map((i) => i.original)).toEqual(["oque", "voce"]);
  });

  it("leaves alone the word the caret touches", () => {
    const m = memory();
    expect(pickAutoFixes(issuesOf(m, text), 27, m).apply.map((i) => i.original)).toEqual(["oque"]);
    expect(pickAutoFixes(issuesOf(m, text), 23, m).apply.map((i) => i.original)).toEqual(["oque"]);
    expect(pickAutoFixes(issuesOf(m, text), 28, m).apply.map((i) => i.original)).toEqual(["oque", "voce"]);
  });

  it("leaves alone the text the field had when it was first focused", () => {
    const m = memory();
    m.initial.add(text);
    expect(pickAutoFixes(issuesOf(m, text), text.length, m).apply).toEqual([]);
  });

  it("leaves alone a fix the person turned down anywhere in the field", () => {
    const m = memory();
    m.declined.add(pairOf(voce));
    expect(pickAutoFixes(issuesOf(m, text), text.length, m).apply.map((i) => i.original)).toEqual(["oque"]);
  });
});

describe("settle after automatic fixes", () => {
  it("marks each new word and keeps the issues left without a new check", () => {
    const m = memory();
    const fixed = fixOnItsOwn(m, text);
    expect(fixed).toBe("A gente fomos ver o que você quer.");
    expect(marksOf(m, fixed).map((mark) => [mark.original, mark.suggestion, mark.at])).toEqual([
      ["o que", "oque", fixed.indexOf("o que")],
      ["você", "voce", fixed.indexOf("você")],
    ]);
    expect(issuesOf(m, fixed).map((i) => [i.original, i.at])).toEqual([["fomos", 8]]);
  });

  it("moves the marks when another fix of the line is applied by hand", () => {
    const m = memory();
    const fixed = fixOnItsOwn(m, text);
    const { edits, applied } = planApply(issuesOf(m, fixed));
    settle(m, applied, false);
    const after = applyEdits(fixed, edits);
    expect(after).toBe("A gente foi ver o que você quer.");
    expect(marksOf(m, after).map((mark) => [mark.original, mark.at])).toEqual([
      ["o que", after.indexOf("o que")],
      ["você", after.indexOf("você")],
    ]);
  });

  it("never makes again a fix an undo of the field brought back, one edit or all of them", () => {
    const m = memory();
    fixOnItsOwn(m, text);
    const { edits } = planApply(pickAutoFixes(issuesOf(memory(), text), text.length, memory()).apply);
    const halfway = applyEdits(text, edits.slice(0, 1));
    expect(halfway).toBe("A gente fomos ver oque você quer.");
    for (const now of [halfway, text]) {
      const picked = pickAutoFixes(issuesOf(m, now), now.length, m);
      expect(picked.apply).toEqual([]);
      expect(picked.reverted).toContain(pairOf(oque));
    }
  });
});

describe("takeBack", () => {
  it("puts the old word back, keeps the other marks and turns that fix down", () => {
    const m = memory();
    const fixed = fixOnItsOwn(m, text);
    const mark = marksOf(m, fixed).find((x) => x.original === "você")!;
    const own = m.fixed.get(mark.line)!.find((x) => x.start === mark.start)!;
    const { line, back } = takeBack(m, mark.line, own);
    const after = fixed.slice(0, mark.at) + mark.suggestion + fixed.slice(mark.until);
    expect(line).toBe(after);
    expect(back).toMatchObject({ original: "voce", suggestion: "você", start: mark.start });
    expect(issuesOf(m, after).map((i) => i.original)).toEqual(["fomos"]);
    expect(marksOf(m, after).map((x) => x.original)).toEqual(["o que"]);
    expect(pickAutoFixes(issuesOf(m, after), after.length, m).apply).toEqual([]);
    expect(m.declined.has(pairOf(voce))).toBe(true);
  });
});
