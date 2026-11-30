import { describe, siteEnabled, type Settings } from "../shared/settings";
import type { CheckError, CheckResponse, Issue, Message } from "../shared/types";
import { replaceInControl, replaceInEditable } from "./apply";
import { isTextControl, resolveField, topHost, unsupportedHosts, type Field } from "./fields";
import { Overlay, type BadgeState, type Mark } from "./overlay";
import { afterApply, dictionaryKey, locate, narrow, pickLines, splitLines, type Located } from "./paragraphs";
import { clip, controlRects, editableRects, visibleBox, type Box } from "./rects";
import { EditableModel } from "./text-model";

const typingPause = 1000;
const focusPause = 300;
const busyRetry = 500;
const resultsKept = 300;
const maxInflight = 2;

interface FieldState {
  el: Field;
  results: Map<string, Issue[]>;
  ignored: Set<string>;
  inflight: Map<string, Set<string>>;
  timer: ReturnType<typeof setTimeout> | undefined;
  lastInput: number;
  error: CheckError | null;
  resetsAt: string | undefined;
  model: EditableModel | null;
  marks: Mark[];
}

const host = topHost();
const states = new WeakMap<Field, FieldState>();
let settings: Pick<Settings, "enabled" | "disabledSites"> = { enabled: true, disabledSites: [] };
let dictionary = new Set<string>();
let active: FieldState | null = null;
let frame = 0;
let alive = true;
let lastCount = 0;
let requests = 0;

const overlay = new Overlay({ apply, ignore });
const resizes = new ResizeObserver(() => requestRender());

function on(): boolean {
  return alive && !unsupportedHosts.has(host) && siteEnabled(settings, host);
}

async function send<T>(message: Message): Promise<T | null> {
  try {
    return (await chrome.runtime.sendMessage(message)) as T;
  } catch {
    if (!chrome.runtime?.id) {
      alive = false;
      overlay.clear();
    }
    return null;
  }
}

function stateOf(el: Field): FieldState {
  const known = states.get(el);
  if (known) return known;
  const state: FieldState = {
    el, results: new Map(), ignored: new Set(), inflight: new Map(), timer: undefined, lastInput: 0,
    error: null, resetsAt: undefined, model: null, marks: [],
  };
  if (!isTextControl(el)) {
    new MutationObserver(() => {
      state.model = null;
      if (active === state) requestRender();
    }).observe(el, { childList: true, characterData: true, subtree: true });
  }
  states.set(el, state);
  return state;
}

function textOf(state: FieldState): { text: string; model: EditableModel | null } {
  if (isTextControl(state.el)) return { text: state.el.value, model: null };
  state.model ??= new EditableModel(state.el);
  return { text: state.model.text, model: state.model };
}

function focused(el: Field): boolean {
  return el.matches(":focus") || el.matches(":focus-within");
}

function caretOf(state: FieldState): number | null {
  if (!focused(state.el)) return null;
  if (isTextControl(state.el)) {
    const { selectionStart, selectionEnd } = state.el;
    return selectionStart !== null && selectionStart === selectionEnd ? selectionStart : null;
  }
  const selection = getSelection();
  if (!selection || selection.rangeCount === 0 || !selection.isCollapsed || !selection.anchorNode) return null;
  return textOf(state).model?.offset(selection.anchorNode, selection.anchorOffset) ?? null;
}

function schedule(state: FieldState, delay: number): void {
  clearTimeout(state.timer);
  state.timer = setTimeout(() => void runCheck(state), delay);
}

function prune(state: FieldState, present: Set<string>): void {
  if (state.results.size <= resultsKept) return;
  for (const line of state.results.keys()) {
    if (!present.has(line)) state.results.delete(line);
  }
}

async function runCheck(state: FieldState): Promise<void> {
  if (!on() || !state.el.isConnected) return;
  const lines = splitLines(textOf(state).text);
  const present = new Set(lines.map((l) => l.text));
  for (const [id, sent] of state.inflight) {
    if (![...sent].some((line) => present.has(line))) {
      state.inflight.delete(id);
      void send({ type: "abort", requestId: id });
    }
  }
  if (state.inflight.size >= maxInflight) {
    schedule(state, busyRetry);
    return;
  }
  const known = (line: string) => state.results.has(line) || [...state.inflight.values()].some((sent) => sent.has(line));
  const picked = pickLines(lines, caretOf(state), known);
  if (picked.length === 0) {
    requestRender();
    return;
  }
  requests += 1;
  const id = `${Date.now().toString(36)}-${requests}-${Math.random().toString(36).slice(2)}`;
  state.inflight.set(id, new Set(picked));
  requestRender();
  if (state.inflight.size < maxInflight && pickLines(lines, null, known).length > 0) schedule(state, 0);
  const response = await send<CheckResponse>({ type: "check", requestId: id, paragraphs: picked });
  state.inflight.delete(id);
  if (response?.ok) {
    picked.forEach((line, i) => state.results.set(line, (response.paragraphs[i] ?? []).map(narrow)));
    state.error = null;
    prune(state, present);
    if (Date.now() - state.lastInput >= typingPause) schedule(state, 100);
  } else if (response && response.error !== "aborted") {
    state.error = response.error;
    state.resetsAt = response.resetsAt;
  }
  requestRender();
}

function requestRender(): void {
  if (frame === 0) {
    frame = requestAnimationFrame(() => {
      frame = 0;
      render();
    });
  }
}

function report(count: number): void {
  if (count === lastCount) return;
  lastCount = count;
  void send({ type: "count", count });
}

function render(): void {
  const state = active;
  if (!on() || !state || !state.el.isConnected) {
    overlay.clear();
    report(0);
    return;
  }
  const { text, model } = textOf(state);
  const located = locate(splitLines(text), state.results, state.ignored, dictionary);
  const field = visibleBox(state.el);
  const measured = isTextControl(state.el) ? controlRects(state.el, located, overlay.scratch) : model ? editableRects(model, located) : [];
  state.marks = located.map((issue, i) => ({
    issue,
    boxes: (measured[i] ?? []).map((b) => clip(b, field)).filter((b): b is Box => b !== null),
  }));
  let badge: BadgeState = { kind: "count", count: located.length };
  if (located.length === 0 && state.inflight.size > 0) badge = { kind: "checking" };
  else if (located.length === 0 && state.error) badge = { kind: "error", message: describe({ error: state.error, resetsAt: state.resetsAt }) };
  overlay.draw(state.marks, field, badge);
  report(located.length);
}

function updateCard(): void {
  const state = active;
  if (!state || !on()) return;
  const caret = caretOf(state);
  const hit = caret === null ? undefined : state.marks.find((m) => m.boxes.length > 0 && caret >= m.issue.at && caret <= m.issue.until);
  if (!hit) {
    if (overlay.cardOpen !== null) {
      overlay.hideCard();
      requestRender();
    }
    return;
  }
  if (overlay.cardOpen !== hit.issue.key) overlay.showCard(hit);
}

function apply(issue: Located): void {
  const state = active;
  if (!state) return;
  const { text, model } = textOf(state);
  if (text.slice(issue.at, issue.until) !== issue.original) {
    requestRender();
    return;
  }
  const issues = state.results.get(issue.line) ?? [];
  const applied = issues.find((i) => i.start === issue.start && i.original === issue.original && i.suggestion === issue.suggestion);
  if (applied) {
    const next = afterApply(issue.line, issues, applied);
    state.results.set(next.line, next.issues);
  }
  if (isTextControl(state.el)) replaceInControl(state.el, issue.at, issue.until, issue.suggestion);
  else if (model) replaceInEditable(model, issue.at, issue.until, issue.suggestion);
  state.model = null;
  requestRender();
}

function ignore(issue: Located): void {
  active?.ignored.add(issue.key);
  requestRender();
}

function activate(field: Field): void {
  if (active?.el === field) return;
  overlay.hideCard();
  if (active) resizes.unobserve(active.el);
  active = stateOf(field);
  resizes.observe(field);
  schedule(active, focusPause);
}

document.addEventListener(
  "focusin",
  (event) => {
    if (!on()) return;
    const field = resolveField(event.composedPath()[0] ?? null);
    if (field) activate(field);
    requestRender();
  },
  true,
);

document.addEventListener(
  "focusout",
  () => {
    if (overlay.cardOpen !== null) {
      overlay.hideCard();
      requestRender();
    }
  },
  true,
);

document.addEventListener(
  "input",
  (event) => {
    if (!on()) return;
    if (!active || !event.composedPath().includes(active.el)) {
      const field = resolveField(event.composedPath()[0] ?? null);
      if (!field) return;
      activate(field);
    }
    const state = active;
    if (!state) return;
    state.model = null;
    state.lastInput = Date.now();
    schedule(state, typingPause);
    overlay.hideCard();
    requestRender();
  },
  true,
);

for (const type of ["click", "keyup"] as const) document.addEventListener(type, () => updateCard(), true);
document.addEventListener("selectionchange", () => updateCard());
document.addEventListener(
  "keydown",
  (event) => {
    if (event.key === "Escape" && overlay.cardOpen !== null) {
      overlay.hideCard();
      requestRender();
    }
  },
  true,
);
addEventListener("scroll", () => requestRender(), { capture: true, passive: true });
addEventListener("resize", () => requestRender(), { passive: true });

chrome.runtime.onMessage.addListener((message: Message, _sender, reply) => {
  if (message.type === "ping") reply({ on: on() });
  return false;
});

function learn(words: string[] | undefined): void {
  dictionary = new Set((words ?? []).map(dictionaryKey));
}

chrome.storage.onChanged.addListener((changes, area) => {
  if (area !== "local") return;
  if (changes.dictionary) {
    learn(changes.dictionary.newValue as string[] | undefined);
    requestRender();
  }
  if (!changes.enabled && !changes.disabledSites) return;
  settings = {
    enabled: changes.enabled ? (changes.enabled.newValue as boolean | undefined) ?? true : settings.enabled,
    disabledSites: changes.disabledSites ? (changes.disabledSites.newValue as string[] | undefined) ?? [] : settings.disabledSites,
  };
  if (on() && active) schedule(active, focusPause);
  requestRender();
});

void chrome.storage.local.get(["enabled", "disabledSites", "dictionary"]).then((stored) => {
  settings = { enabled: (stored.enabled as boolean | undefined) ?? true, disabledSites: (stored.disabledSites as string[] | undefined) ?? [] };
  learn(stored.dictionary as string[] | undefined);
  const field = on() ? resolveField(document.activeElement) : null;
  if (field) activate(field);
  requestRender();
});
