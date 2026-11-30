import type { Issue } from "../shared/types";

export const maxLineChars = 2000;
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

// Places the issues known for each line at their offsets in the whole text, leaving out the ignored ones.
export function locate(lines: Line[], results: Map<string, Issue[]>, ignored: Set<string>): Located[] {
  const located: Located[] = [];
  for (const line of lines) {
    for (const issue of results.get(line.text) ?? []) {
      const key = ignoreKey(line.text, issue);
      if (ignored.has(key)) continue;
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
