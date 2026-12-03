const codeEditors = ".cm-editor, .CodeMirror, .monaco-editor, .ace_editor, [data-proofreader='off'], [data-quindim='off']";
const unsafeInputModes = new Set(["numeric", "decimal", "tel", "email", "url", "search", "none"]);

export type Field = HTMLTextAreaElement | HTMLInputElement | HTMLElement;

export function isTextControl(el: Element): el is HTMLTextAreaElement | HTMLInputElement {
  return el instanceof HTMLTextAreaElement || el instanceof HTMLInputElement;
}

function editableState(el: HTMLElement): boolean {
  if (typeof el.isContentEditable === "boolean") return el.isContentEditable;
  for (let node: HTMLElement | null = el; node; node = node.parentElement) {
    const value = node.getAttribute("contenteditable");
    if (value === null || value === "inherit") continue;
    return value !== "false";
  }
  return false;
}

function plainAutocomplete(el: HTMLElement): boolean {
  const value = (el.getAttribute("autocomplete") ?? "").trim().toLowerCase();
  return value === "" || value === "on" || value === "off";
}

function safeControl(el: HTMLTextAreaElement | HTMLInputElement): boolean {
  if (el.readOnly || el.disabled) return false;
  if (el instanceof HTMLInputElement && el.type !== "text") return false;
  if (unsafeInputModes.has((el.getAttribute("inputmode") ?? "").toLowerCase())) return false;
  return plainAutocomplete(el);
}

// Returns the field to check for the element that got focus or input, or null when it must never be read.
export function resolveField(target: EventTarget | null): Field | null {
  if (!(target instanceof HTMLElement)) return null;
  if (target.closest(codeEditors)) return null;
  if (isTextControl(target)) return safeControl(target) ? target : null;
  if (!editableState(target)) return null;
  let host = target;
  while (host.parentElement && editableState(host.parentElement)) host = host.parentElement;
  return host.closest(codeEditors) ? null : host;
}

// Names the site the person sees in the address bar, also from inside a frame.
export function topHost(): string {
  const ancestors = location.ancestorOrigins;
  if (ancestors && ancestors.length > 0) {
    try {
      return new URL(ancestors[ancestors.length - 1] ?? "").hostname;
    } catch {
      return location.hostname;
    }
  }
  return location.hostname;
}

export const unsupportedHosts = new Set(["docs.google.com"]);
