import { describe, pauseOf, siteEnabled, type Settings } from "../shared/settings";
import type { CheckError, CheckResponse, Issue, Message } from "../shared/types";
import { replaceInControl, replaceInEditable } from "./apply";
import { applyEdits, planApply, planUndo, type Edit } from "./edits";
import { isTextControl, resolveField, topHost, unsupportedHosts, type Field } from "./fields";
import type { BadgeState, Mark, Undo } from "./model";
import { Overlay } from "./overlay";
import { afterApply, dictionaryKey, locate, narrow, openUnit, pickLines, splitSentences, wordOf, worthChecking, type Located } from "./paragraphs";
import { clip, clippers, controlRects, editableRects, visibleBox, type Box } from "./rects";
import { EditableModel } from "./text-model";
import { nextBadge } from "./view";

const sentencePause = 250;
const focusPause = 300;
const busyRetry = 500;
const resultsKept = 300;
const maxInflight = 3;
const cleanFor = 1500;
const watchEvery = 250;

interface FieldState {
  el: Field;
  results: Map<string, Issue[]>;
  ignored: Set<string>;
  inflight: Map<string, Set<string>>;
  timer: ReturnType<typeof setTimeout> | undefined;
  lastInput: number;
  error: CheckError | null;
  errorSetup: number;
  resetsAt: string | undefined;
  model: EditableModel | null;
  marks: Mark[];
  clipping: Element[];
  badge: BadgeState;
  cleanUntil: number;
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
let applying = false;
let typingPause = pauseOf(undefined);
let setup = 0;
let watcher: ReturnType<typeof setInterval> | undefined;
let drawnAt: DOMRect | null = null;

const overlay = new Overlay({ apply, ignore, ignoreAlways, turnOffSite, openSettings, retry }, () => requestRender());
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
    error: null, errorSetup: 0, resetsAt: undefined, model: null, marks: [], clipping: [],
    badge: { kind: "count", count: 0 }, cleanUntil: 0,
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
  const lines = splitSentences(textOf(state).text);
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
  const caret = caretOf(state);
  const waited = Date.now() - state.lastInput;
  const open = waited < typingPause ? openUnit(lines, caret) : null;
  const held = open && worthChecking(open.text) && !known(open.text) ? open : null;
  const picked = pickLines(lines, caret, known, held);
  if (picked.length === 0) {
    if (held) schedule(state, typingPause - waited);
    requestRender();
    return;
  }
  requests += 1;
  const id = `${Date.now().toString(36)}-${requests}-${Math.random().toString(36).slice(2)}`;
  state.inflight.set(id, new Set(picked));
  requestRender();
  if (state.inflight.size < maxInflight && pickLines(lines, null, known, held).length > 0) schedule(state, 0);
  else if (held) schedule(state, typingPause - waited);
  const asked = setup;
  const response = await send<CheckResponse>({ type: "check", requestId: id, paragraphs: picked });
  state.inflight.delete(id);
  if (response?.ok) {
    picked.forEach((line, i) => state.results.set(line, (response.paragraphs[i] ?? []).map(narrow)));
    state.error = null;
    prune(state, present);
    schedule(state, 100);
  } else if (response && response.error !== "aborted" && asked === setup) {
    state.error = response.error;
    state.errorSetup = asked;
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

function stopWatching(): void {
  clearInterval(watcher);
  watcher = undefined;
  drawnAt = null;
}

// Redraws when the field moves without any event saying so, as when the site rearranges itself or the window changes monitor.
function watch(el: Field): void {
  drawnAt = el.getBoundingClientRect();
  watcher ??= setInterval(() => {
    const state = active;
    if (!state || !drawnAt || document.hidden) return;
    const now = state.el.getBoundingClientRect();
    const was = drawnAt;
    const moved = Math.abs(now.left - was.left) > 0.5 || Math.abs(now.top - was.top) > 0.5 || Math.abs(now.width - was.width) > 0.5 || Math.abs(now.height - was.height) > 0.5;
    if (moved) requestRender();
  }, watchEvery);
}

function render(): void {
  const state = active;
  if (!on() || !state || !state.el.isConnected) {
    overlay.clear();
    stopWatching();
    report(0);
    return;
  }
  const { text, model } = textOf(state);
  const lines = splitSentences(text);
  const located = locate(lines, state.results, state.ignored, dictionary);
  const field = visibleBox(state.el, state.clipping);
  const measured = isTextControl(state.el) ? controlRects(state.el, located, overlay.scratch) : model ? editableRects(model, located) : [];
  state.marks = located.map((issue, i) => ({
    issue,
    boxes: (measured[i] ?? []).map((b) => (field ? clip(b, field) : null)).filter((b): b is Box => b !== null),
  }));
  const worth = new Set(lines.map((l) => l.text).filter(worthChecking));
  const checked = [...worth].filter((line) => state.results.has(line)).length;
  const error = state.error && state.errorSetup === setup ? { error: state.error, message: describe({ error: state.error, resetsAt: state.resetsAt }) } : null;
  let badge = nextBadge(state.badge, located.length, state.inflight.size, error, checked, worth.size);
  if (badge.kind === "clean" && state.badge.kind !== "clean") {
    state.cleanUntil = Date.now() + cleanFor;
    setTimeout(requestRender, cleanFor + 50);
  } else if (badge.kind === "clean" && Date.now() >= state.cleanUntil) {
    badge = { kind: "count", count: 0 };
  }
  state.badge = badge;
  overlay.draw({
    marks: state.marks,
    field,
    badge,
    progress: { checked, total: worth.size, checking: state.inflight.size > 0 || (checked < worth.size && !error) },
    error,
  });
  if (located.length > 0 || badge.kind !== "count" || overlay.listOpen) watch(state.el);
  else stopWatching();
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

// Updates the known issues of each changed line, so the others stay underlined without a new check.
function settle(state: FieldState, applied: Located[]): void {
  const now = new Map<string, string>();
  for (const issue of applied) {
    const line = now.get(issue.line) ?? issue.line;
    const issues = state.results.get(line) ?? [];
    const match = issues.find((i) => i.start === issue.start && i.original === issue.original && i.suggestion === issue.suggestion);
    if (!match) continue;
    const next = afterApply(line, issues, match);
    state.results.set(next.line, next.issues);
    now.set(issue.line, next.line);
  }
}

const settled = () => new Promise<void>((resolve) => setTimeout(resolve, 0));

// Makes the edits one by one; a rich editor gets a turn of the event loop between them to take in the last one.
async function replaceAll(state: FieldState, edits: Edit[]): Promise<boolean> {
  applying = true;
  try {
    for (const [i, edit] of edits.entries()) {
      if (isTextControl(state.el)) {
        if (!replaceInControl(state.el, edit.at, edit.until, edit.text)) return false;
        continue;
      }
      if (i > 0) await settled();
      if (!replaceInEditable(new EditableModel(state.el), edit.at, edit.until, edit.text)) return false;
    }
    return true;
  } finally {
    applying = false;
    state.model = null;
  }
}

async function apply(issues: Located[]): Promise<Undo | null> {
  const state = active;
  if (!state) return null;
  const text = textOf(state).text;
  const fresh = issues.filter((i) => text.slice(i.at, i.until) === i.original);
  requestRender();
  if (fresh.length === 0) return null;
  const { edits, applied } = planApply(fresh);
  settle(state, applied);
  const done = await replaceAll(state, edits);
  requestRender();
  if (!done) return null;
  const expected = applyEdits(text, edits);
  const undo = planUndo(edits);
  return () => {
    if (active !== state) return;
    state.model = null;
    if (textOf(state).text !== expected) return;
    void replaceAll(state, undo).then(() => requestRender());
  };
}

function ignore(issues: Located[]): Undo {
  const state = active;
  const keys = issues.map((i) => i.key).filter((key) => state && !state.ignored.has(key));
  for (const key of keys) state?.ignored.add(key);
  for (const issue of issues) void send({ type: "forget", paragraph: issue.line, original: issue.original });
  requestRender();
  return () => {
    for (const key of keys) state?.ignored.delete(key);
    requestRender();
  };
}

async function ignoreAlways(issue: Located): Promise<Undo | null> {
  const word = wordOf(issue);
  if (!word) return null;
  void send({ type: "forget", paragraph: issue.line, original: issue.original });
  const known = ((await chrome.storage.local.get("dictionary")).dictionary as string[] | undefined) ?? [];
  if (known.some((w) => dictionaryKey(w) === dictionaryKey(word))) return null;
  await chrome.storage.local.set({ dictionary: [...known, word] });
  return () => {
    void chrome.storage.local.get("dictionary").then(async (stored) => {
      const words = (stored.dictionary as string[] | undefined) ?? [];
      await chrome.storage.local.set({ dictionary: words.filter((w) => w !== word) });
    });
  };
}

function turnOffSite(): void {
  void chrome.storage.local.get("disabledSites").then(async (stored) => {
    const sites = (stored.disabledSites as string[] | undefined) ?? [];
    if (!sites.includes(host)) await chrome.storage.local.set({ disabledSites: [...sites, host] });
  });
}

function openSettings(): void {
  void send({ type: "open-settings" });
}

function retry(): void {
  const state = active;
  if (!state) return;
  state.error = null;
  state.resetsAt = undefined;
  schedule(state, 0);
  requestRender();
}

function activate(field: Field): void {
  if (active?.el === field) return;
  overlay.hideCard();
  overlay.closeList();
  if (active) resizes.unobserve(active.el);
  active = stateOf(field);
  active.clipping = clippers(field);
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
    schedule(state, sentencePause);
    overlay.hideCard();
    if (!applying) overlay.typed();
    requestRender();
  },
  true,
);

for (const type of ["click", "keyup"] as const) document.addEventListener(type, () => updateCard(), true);
document.addEventListener("selectionchange", () => updateCard());
addEventListener(
  "keydown",
  (event) => {
    if (overlay.key(event)) {
      event.preventDefault();
      event.stopImmediatePropagation();
      requestRender();
      return;
    }
    if (event.key === "Escape" && overlay.cardOpen !== null) {
      overlay.hideCard();
      requestRender();
    }
  },
  true,
);
document.addEventListener(
  "mousedown",
  (event) => {
    if (overlay.listOpen && !event.composedPath().includes(overlay.element)) overlay.closeList();
  },
  true,
);
addEventListener("scroll", () => requestRender(), { capture: true, passive: true });
addEventListener("resize", () => requestRender(), { passive: true });
visualViewport?.addEventListener("resize", () => requestRender(), { passive: true });
visualViewport?.addEventListener("scroll", () => requestRender(), { passive: true });

function followDensity(): void {
  matchMedia(`(resolution: ${devicePixelRatio}dppx)`).addEventListener("change", () => {
    requestRender();
    followDensity();
  }, { once: true });
}
followDensity();

// Opens the list of the field being typed in, for the keyboard shortcut; only the frame that has the focus answers.
function openListHere(): void {
  if (!on() || !document.hasFocus()) return;
  const field = active && focused(active.el) ? active.el : resolveField(document.activeElement);
  if (!field) return;
  activate(field);
  overlay.openList();
  requestRender();
}

chrome.runtime.onMessage.addListener((message: Message, _sender, reply) => {
  if (message.type === "ping") reply({ on: on() });
  if (message.type === "open-list") openListHere();
  return false;
});

void send<string>({ type: "shortcut" }).then((keys) => {
  if (keys) overlay.shortcut = keys;
});

function learn(words: string[] | undefined): void {
  dictionary = new Set((words ?? []).map(dictionaryKey));
}

// Forgets the errors of the connection that was replaced and checks the field being typed in again through the new one.
function setupChanged(): void {
  setup += 1;
  const state = active;
  if (state) {
    for (const id of state.inflight.keys()) void send({ type: "abort", requestId: id });
    state.inflight.clear();
    state.error = null;
    if (on()) schedule(state, 0);
  }
  requestRender();
}

chrome.storage.onChanged.addListener((changes, area) => {
  if (area !== "local") return;
  if (changes.connection || changes.serverUrl || changes.accessKey) setupChanged();
  if (changes.typingPause) typingPause = pauseOf(changes.typingPause.newValue);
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

void chrome.storage.local.get(["enabled", "disabledSites", "dictionary", "typingPause"]).then((stored) => {
  typingPause = pauseOf(stored.typingPause);
  settings = { enabled: (stored.enabled as boolean | undefined) ?? true, disabledSites: (stored.disabledSites as string[] | undefined) ?? [] };
  learn(stored.dictionary as string[] | undefined);
  const field = on() ? resolveField(document.activeElement) : null;
  if (field) activate(field);
  requestRender();
});
