import { describe, expect, it } from "vitest";
import { resolveField } from "../src/content/fields";

function make(html: string): HTMLElement {
  document.body.innerHTML = html;
  return document.getElementById("target")!;
}

describe("resolveField", () => {
  it("accepts textareas, plain text inputs and contenteditable hosts", () => {
    expect(resolveField(make(`<textarea id="target"></textarea>`))).not.toBeNull();
    expect(resolveField(make(`<input id="target">`))).not.toBeNull();
    expect(resolveField(make(`<input id="target" type="text" autocomplete="off">`))).not.toBeNull();
    const inner = make(`<div contenteditable="true" id="host"><p><span id="target">oi</span></p></div>`);
    expect(resolveField(inner)?.id).toBe("host");
  });

  it("never reads fields that may hold secrets or personal data", () => {
    for (const html of [
      `<input id="target" type="password">`,
      `<input id="target" type="email">`,
      `<input id="target" type="number">`,
      `<input id="target" type="tel">`,
      `<input id="target" type="url">`,
      `<input id="target" type="search">`,
      `<input id="target" autocomplete="cc-number">`,
      `<input id="target" autocomplete="one-time-code">`,
      `<input id="target" autocomplete="username">`,
      `<input id="target" autocomplete="section-billing street-address">`,
      `<input id="target" inputmode="numeric">`,
      `<textarea id="target" readonly></textarea>`,
      `<textarea id="target" disabled></textarea>`,
    ]) {
      expect(resolveField(make(html)), html).toBeNull();
    }
  });

  it("leaves code editors and opted-out areas alone", () => {
    expect(resolveField(make(`<div class="cm-editor"><div contenteditable="true" id="target">x</div></div>`))).toBeNull();
    expect(resolveField(make(`<div class="monaco-editor"><textarea id="target"></textarea></div>`))).toBeNull();
    expect(resolveField(make(`<div data-proofreader="off"><textarea id="target"></textarea></div>`))).toBeNull();
    expect(resolveField(make(`<div data-quindim="off"><textarea id="target"></textarea></div>`))).toBeNull();
    expect(resolveField(make(`<div contenteditable="true"><span contenteditable="false" id="target">chip</span></div>`))).toBeNull();
    expect(resolveField(make(`<div id="target">texto</div>`))).toBeNull();
  });
});
