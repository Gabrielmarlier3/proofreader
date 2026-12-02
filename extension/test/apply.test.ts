import { describe, expect, it } from "vitest";

(document as unknown as { execCommand: () => boolean }).execCommand ??= () => false;
import { placeCaret, replaceInControl } from "../src/content/apply";
import { caretAfter } from "../src/content/edits";
import { EditableModel } from "../src/content/text-model";

describe("placeCaret", () => {
  it("keeps the caret of a textarea where the person was typing after a fix before it", () => {
    document.body.innerHTML = "<textarea></textarea>";
    const el = document.querySelector("textarea")!;
    el.value = "Eu vou amanha. E depois";
    el.focus();
    el.setSelectionRange(el.value.length, el.value.length);
    const edits = [{ at: 7, until: 13, text: "amanhã cedo", was: "amanha" }];
    const caret = el.selectionStart!;
    replaceInControl(el, 7, 13, "amanhã cedo");
    placeCaret(el, caretAfter(caret, edits));
    expect(el.value).toBe("Eu vou amanhã cedo. E depois");
    expect(el.selectionStart).toBe(el.value.length);
    expect(el.selectionEnd).toBe(el.value.length);
  });

  it("puts the caret of a rich editor back on the text node it was in", () => {
    document.body.innerHTML = `<div contenteditable="true" id="host"><p>Eu vou <b>amanhã</b> e depois</p></div>`;
    const root = document.getElementById("host")!;
    const model = new EditableModel(root);
    placeCaret(root, model.text.indexOf("amanhã") + "amanhã".length);
    const selection = getSelection()!;
    expect(selection.isCollapsed).toBe(true);
    expect(selection.anchorNode?.textContent).toBe("amanhã");
    expect(selection.anchorOffset).toBe("amanhã".length);
    placeCaret(root, model.text.indexOf(" e depois") + " e depois".length);
    expect(selection.anchorNode?.textContent).toBe(" e depois");
  });
});
