import type { Located } from "./paragraphs";

export interface Edit {
  at: number;
  until: number;
  text: string;
  was: string;
}

// Orders the replacements of several issues from the end of the text to its start, so each leaves the next one's offsets alone, and drops overlaps.
export function planApply(issues: Located[]): { edits: Edit[]; applied: Located[] } {
  const sorted = [...issues].sort((a, b) => a.at - b.at || a.until - b.until);
  const applied: Located[] = [];
  for (const issue of sorted) {
    const last = applied.at(-1);
    if (last && issue.at < last.until) continue;
    applied.push(issue);
  }
  applied.reverse();
  return { edits: applied.map((i) => ({ at: i.at, until: i.until, text: i.suggestion, was: i.original })), applied };
}

// The replacements that put the original words back once every edit of planApply is in the text, again from the end to the start.
export function planUndo(edits: Edit[]): Edit[] {
  const ascending = [...edits].sort((a, b) => a.at - b.at);
  let shift = 0;
  const undo = ascending.map((edit) => {
    const at = edit.at + shift;
    shift += edit.text.length - (edit.until - edit.at);
    return { at, until: at + edit.text.length, text: edit.was, was: edit.text };
  });
  return undo.reverse();
}

// Applies edits to a plain string, as a field would after each replacement.
export function applyEdits(text: string, edits: Edit[]): string {
  return edits.reduce((current, edit) => current.slice(0, edit.at) + edit.text + current.slice(edit.until), text);
}

// Where a caret lands once the edits are in: moved by each edit before it, and to the end of an edit it was inside of.
export function caretAfter(caret: number, edits: Edit[]): number {
  let shift = 0;
  for (const edit of edits) {
    if (edit.until <= caret) shift += edit.text.length - (edit.until - edit.at);
    else if (edit.at < caret) shift += edit.at + edit.text.length - caret;
  }
  return caret + shift;
}
