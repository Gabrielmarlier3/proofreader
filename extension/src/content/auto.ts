import type { Issue } from "../shared/types";
import { afterApply, ignoreKey, type Located } from "./paragraphs";

export interface AutoMemory {
  results: Map<string, Issue[]>;
  fixed: Map<string, Issue[]>;
  ignored: Set<string>;
  initial: Set<string>;
  done: Set<string>;
  declined: Set<string>;
}

// The pair of words an automatic fix swaps, so a fix the person took back is not made again anywhere in the field.
export function pairOf(issue: Pick<Issue, "original" | "suggestion">): string {
  return `${issue.original}\u0000${issue.suggestion}`;
}

// Picks the spelling fixes that go in on their own and names those an undo brought back, which are never made again.
export function pickAutoFixes(located: Located[], caret: number, memory: AutoMemory): { apply: Located[]; reverted: string[] } {
  const apply: Located[] = [];
  const reverted: string[] = [];
  for (const issue of located) {
    if (issue.kind !== "spelling" || memory.initial.has(issue.line) || memory.declined.has(pairOf(issue))) continue;
    if (memory.done.has(issue.key)) {
      reverted.push(pairOf(issue));
      continue;
    }
    if (caret >= issue.at && caret <= issue.until) continue;
    apply.push(issue);
  }
  return { apply, reverted };
}

// The mark of a fix made on its own, kept as an issue of the fixed line whose original is the new word and suggestion the old one.
export function markOf(applied: Issue): Issue {
  return { ...applied, end: applied.start + applied.suggestion.length, original: applied.suggestion, suggestion: applied.original };
}


// Updates the issues and fix marks of each changed line; an automatic fix also keeps the keys an undo can bring back.
export function settle(memory: AutoMemory, applied: Located[], auto: boolean): void {
  const now = new Map<string, string>();
  for (const [index, issue] of applied.entries()) {
    const line = now.get(issue.line) ?? issue.line;
    const issues = memory.results.get(line) ?? [];
    const match = issues.find((i) => i.start === issue.start && i.original === issue.original && i.suggestion === issue.suggestion);
    if (!match) continue;
    const next = afterApply(line, issues, match);
    memory.results.set(next.line, next.issues);
    const marks = afterApply(line, memory.fixed.get(line) ?? [], match).issues;
    if (auto) {
      marks.push(markOf(match));
      for (const pending of applied.slice(index)) if (pending.line === issue.line) memory.done.add(ignoreKey(line, pending));
    }
    if (marks.length > 0) memory.fixed.set(next.line, marks);
    if (memory.initial.has(line)) memory.initial.add(next.line);
    now.set(issue.line, next.line);
  }
}

// Turns down an automatic fix: the old word comes back, the other marks move, and the fix is never made again in the field.
export function takeBack(memory: AutoMemory, line: string, mark: Issue): { line: string; back: Issue } {
  const marks = memory.fixed.get(line) ?? [];
  const back = markOf(mark);
  const restored = afterApply(line, marks, mark);
  const kept = afterApply(line, memory.results.get(line) ?? [], mark).issues;
  memory.results.set(restored.line, [...kept, back]);
  memory.fixed.delete(line);
  if (restored.issues.length > 0) memory.fixed.set(restored.line, restored.issues);
  memory.ignored.add(ignoreKey(restored.line, back));
  memory.declined.add(pairOf(back));
  return { line: restored.line, back };
}
