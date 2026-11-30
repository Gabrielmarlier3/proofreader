import type { Issue } from "../shared/types";

export const maxLineChars = 2000;
const space = /\s/;
const maxLinesPerRequest = 3;
const maxCharsPerRequest = 1500;

export interface Line {
  text: string;
  start: number;
}

export interface Located extends Issue {
  line: string;
  at: number;
  until: number;
  key: string;
}

export function splitLines(text: string): Line[] {
  const lines: Line[] = [];
  let start = 0;
  for (const part of text.split("\n")) {
    lines.push({ text: part, start });
    start += part.length + 1;
  }
  return lines;
}

export function worthChecking(text: string): boolean {
  return text.trim().length >= 3 && text.length <= maxLineChars && /\p{L}{2}/u.test(text);
}

export function ignoreKey(line: string, issue: Pick<Issue, "start" | "original">): string {
  return `${line}\u0000${issue.start}\u0000${issue.original}`;
}

// Chooses the lines still unknown to send next, starting with the one under the caret.
export function pickLines(lines: Line[], caret: number | null, known: (text: string) => boolean): string[] {
  const near = (line: Line) => (caret === null ? 0 : caret < line.start ? line.start - caret : Math.max(0, caret - (line.start + line.text.length)));
  const candidates = lines.filter((l) => worthChecking(l.text) && !known(l.text)).sort((a, b) => near(a) - near(b));
  const picked: string[] = [];
  let chars = 0;
  for (const line of candidates) {
    if (picked.includes(line.text)) continue;
    if (picked.length >= maxLinesPerRequest || (picked.length > 0 && chars + line.text.length > maxCharsPerRequest)) break;
    picked.push(line.text);
    chars += line.text.length;
  }
  return picked;
}

// The word "ignore always" adds to the dictionary for a spelling issue of one word, or null for any other issue.
export function wordOf(issue: Pick<Issue, "kind" | "original">): string | null {
  if (issue.kind !== "spelling") return null;
  const word = issue.original.replace(/^[^\p{L}\p{N}]+|[^\p{L}\p{N}]+$/gu, "");
  return word !== "" && !space.test(word) ? word : null;
}

export function dictionaryKey(word: string): string {
  return word.toLocaleLowerCase();
}

// Places the issues known for each line at their offsets in the whole text, leaving out the ignored ones and the dictionary's words.
export function locate(lines: Line[], results: Map<string, Issue[]>, ignored: Set<string>, dictionary: Set<string> = new Set()): Located[] {
  const located: Located[] = [];
  for (const line of lines) {
    for (const issue of results.get(line.text) ?? []) {
      const key = ignoreKey(line.text, issue);
      if (ignored.has(key)) continue;
      const word = wordOf(issue);
      if (word !== null && dictionary.has(dictionaryKey(word))) continue;
      if (line.text.slice(issue.start, issue.end) !== issue.original) continue;
      located.push({ ...issue, line: line.text, at: line.start + issue.start, until: line.start + issue.end, key });
    }
  }
  return located;
}

// Rewrites the issues of a line after one of them was applied, so the others stay without a new check.
export function afterApply(line: string, issues: Issue[], applied: Issue): { line: string; issues: Issue[] } {
  const next = line.slice(0, applied.start) + applied.suggestion + line.slice(applied.end);
  const shift = applied.suggestion.length - (applied.end - applied.start);
  const kept = issues
    .filter((i) => i !== applied && (i.end <= applied.start || i.start >= applied.end))
    .map((i) => (i.start >= applied.end ? { ...i, start: i.start + shift, end: i.end + shift } : i));
  return { line: next, issues: kept };
}


// Shrinks an issue to the words that change, so the underline and the list leave out the words it kept.
export function narrow(issue: Issue): Issue {
  const from = issue.original;
  const to = issue.suggestion;
  let head = 0;
  while (head < from.length && head < to.length && from[head] === to[head]) head += 1;
  while (head > 0 && !space.test(from[head - 1]!)) head -= 1;
  let tail = 0;
  while (tail < from.length - head && tail < to.length - head && from[from.length - 1 - tail] === to[to.length - 1 - tail]) tail += 1;
  while (tail > 0 && !space.test(from[from.length - tail]!)) tail -= 1;
  if (head === 0 && tail === 0) return issue;
  const original = from.slice(head, from.length - tail);
  if (original.trim() === "") return issue;
  return { ...issue, start: issue.start + head, end: issue.end - tail, original, suggestion: to.slice(head, to.length - tail) };
}

// The few words before and after an issue, as the list shows them, with an ellipsis where the line goes on.
export function around(line: string, start: number, end: number, words = 3): { before: string; after: string } {
  const left = line.slice(0, start);
  const right = line.slice(end);
  const before = left.match(new RegExp(`(?:\\S+\\s+){0,${words}}\\S*$`))?.[0] ?? "";
  const after = right.match(new RegExp(`^\\S*(?:\\s+\\S+){0,${words}}`))?.[0] ?? "";
  return {
    before: before.length < left.trimStart().length ? `…${before}` : before,
    after: after.length < right.trimEnd().length ? `${after}…` : after,
  };
}
