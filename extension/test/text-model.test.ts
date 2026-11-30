import { describe, expect, it } from "vitest";
import { EditableModel } from "../src/content/text-model";

function host(html: string): HTMLElement {
  document.body.innerHTML = `<div contenteditable="true" id="host">${html}</div>`;
  return document.getElementById("host")!;
}

describe("EditableModel", () => {
  it("puts a line break between blocks and for each br", () => {
    const model = new EditableModel(host("<div>Oi pessoal</div><div>segue o relatorio<br>abraço</div><p>fim</p>"));
    expect(model.text).toBe("Oi pessoal\nsegue o relatorio\nabraço\nfim\n");
  });

  it("ignores the whitespace that only formats the markup and turns nbsp into a space", () => {
    const model = new EditableModel(host("\n  <p>um&nbsp;dois</p>\n  <p>três</p>\n"));
    expect(model.text).toBe("um dois\ntrês\n");
  });

  it("maps an offset range back to the text nodes, across inline elements", () => {
    const root = host("<p>Eu vou <b>amanha</b> com os menino.</p>");
    const model = new EditableModel(root);
    const at = model.text.indexOf("amanha");
    expect(model.range(at, at + 6)?.toString()).toBe("amanha");
    const span = model.text.indexOf("vou amanha com");
    expect(model.range(span, span + "vou amanha com".length)?.toString()).toBe("vou amanha com");
  });

  it("keeps the text of non-editable chips without mapping it", () => {
    const root = host("<p>Oi <span contenteditable=\"false\">@Maria</span>, tudo bem?</p>");
    const model = new EditableModel(root);
    expect(model.text).toBe("Oi @Maria, tudo bem?\n");
    expect(model.range(3, 9)).toBeNull();
    expect(model.range(11, 15)?.toString()).toBe("tudo");
  });

  it("turns the caret into an offset of the text", () => {
    const root = host("<div>primeira</div><div>segunda linha</div>");
    const model = new EditableModel(root);
    const second = root.children[1]!.firstChild!;
    expect(model.offset(second, 3)).toBe("primeira\n".length + 3);
    expect(model.offset(root, 1)).toBe("primeira\n".length);
    expect(model.offset(document.body, 0)).toBeNull();
  });
});
