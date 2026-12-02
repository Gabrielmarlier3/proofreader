import { isTextControl, type Field } from "./fields";
import { EditableModel } from "./text-model";

// Replaces [at, until) of a textarea or input the way typing would, so undo and page frameworks see it.
export function replaceInControl(el: HTMLTextAreaElement | HTMLInputElement, at: number, until: number, text: string): boolean {
  el.focus();
  el.setSelectionRange(at, until);
  const typed = document.execCommand("insertText", false, text);
  if (typed && el.value.slice(at, at + text.length) === text) return true;
  el.setRangeText(text, at, until, "end");
  el.dispatchEvent(new InputEvent("input", { bubbles: true, inputType: "insertReplacementText", data: text }));
  return el.value.slice(at, at + text.length) === text;
}

// Replaces [at, until) of a contenteditable host by selecting it and inserting the text, as the editor expects.
export function replaceInEditable(model: EditableModel, at: number, until: number, text: string): boolean {
  const range = model.range(at, until);
  const selection = model.root.ownerDocument.getSelection();
  if (!range || !selection) return false;
  model.root.focus();
  selection.removeAllRanges();
  selection.addRange(range);
  if (text === "") return document.execCommand("delete", false);
  return document.execCommand("insertText", false, text);
}

// Puts a collapsed caret at an offset of the text of a field.
export function placeCaret(el: Field, at: number): void {
  if (isTextControl(el)) {
    el.setSelectionRange(at, at);
    return;
  }
  const range = new EditableModel(el).caret(at);
  const selection = el.ownerDocument.getSelection();
  if (!range || !selection) return;
  selection.removeAllRanges();
  selection.addRange(range);
}
