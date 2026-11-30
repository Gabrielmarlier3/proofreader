import type { Issue } from "../shared/types";

export const maxLineChars = 2000;
const space = /\s/;
const maxUnitsPerRequest = 8;
const maxCharsPerRequest = 1500;
const shortestSentence = 3;
const sentencesKept = 2000;
const titles = new Set(["sr", "sra", "srta", "dr", "dra", "prof", "profa", "av", "ex", "obs", "pág", "p", "nº", "mr", "mrs", "ms", "st"]);
const ending = /[.!?…]+["'”’)\]»]*$/u;
const segmenter = new Intl.Segmenter(undefined, { granularity: "sentence" });
const sentenceMemo = new Map<string, { offset: number; text: string; closed: boolean }[]>();

export interface Line {
  text: string;
  start: number;
}

export interface Unit extends Line {
  closed: boolean;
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

// Says whether a sentence reads as finished: it ends in a terminator, not after a title such as "Sr.", and has a few words.
function finished(text: string): boolean {
  if (!ending.test(text) || text.split(/\s+/).length < shortestSentence) return false;
  const last = text.slice(text.search(/\S+$/u));
  return !(last.endsWith(".") && titles.has(last.replace(/\.+$/u, "").toLocaleLowerCase()));
}

function sentencesOf(line: string): { offset: number; text: string; closed: boolean }[] {
  const known = sentenceMemo.get(line);
  if (known) return known;
  const parts: { offset: number; text: string; closed: boolean }[] = [];
  for (const { segment, index } of segmenter.segment(line)) {
    const text = segment.trim();
    if (text === "") continue;
    const offset = index + segment.length - segment.trimStart().length;
    const previous = parts.at(-1);
    if (previous && !previous.closed) {
      previous.text = line.slice(previous.offset, offset + text.length);
      previous.closed = finished(previous.text);
    } else {
      parts.push({ offset, text, closed: finished(text) });
    }
  }
  if (sentenceMemo.size >= sentencesKept) sentenceMemo.clear();
  sentenceMemo.set(line, parts);
  return parts;
}

// Splits a text in sentences, the unit that is checked and cached; a short or unfinished one joins the sentence after it.
export function splitSentences(text: string): Unit[] {
  return splitLines(text).flatMap((line) => sentencesOf(line.text).map((part) => ({ text: part.text, start: line.start + part.offset, closed: part.closed })));
}

export function worthChecking(text: string): boolean {
  return text.trim().length >= 3 && text.length <= maxLineChars && /\p{L}{2}/u.test(text);
}

export function ignoreKey(line: string, issue: Pick<Issue, "start" | "original">): string {
  return `${line}\u0000${issue.start}\u0000${issue.original}`;
}

// The sentence being typed: the one under the caret, unless the caret sits right after the end of a finished one.
export function openUnit(units: Unit[], caret: number | null): Unit | null {
  if (caret === null) return null;
  const unit = units.find((u) => caret >= u.start && caret <= u.start + u.text.length);
  if (!unit) return null;
  return unit.closed && caret === unit.start + unit.text.length ? null : unit;
}

// Chooses the sentences still unknown to send next, starting with the one under the caret and leaving out the one held back.
export function pickLines(lines: Line[], caret: number | null, known: (text: string) => boolean, held: Line | null = null): string[] {
  const near = (line: Line) => (caret === null ? 0 : caret < line.start ? line.start - caret : Math.max(0, caret - (line.start + line.text.length)));
  const candidates = lines
    .filter((l) => worthChecking(l.text) && !known(l.text) && !(held && l.start === held.start && l.text === held.text))
    .sort((a, b) => near(a) - near(b));
  const picked: string[] = [];
  let chars = 0;
  for (const line of candidates) {
    if (picked.includes(line.text)) continue;
    if (picked.length >= maxUnitsPerRequest || (picked.length > 0 && chars + line.text.length > maxCharsPerRequest)) break;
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
