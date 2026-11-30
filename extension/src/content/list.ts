import { counted, t } from "../shared/i18n";
import { button, clamp, element, icon, icons, place } from "../shared/dom";
import type { Actions, Snapshot, Undo } from "./model";
import type { Located } from "./paragraphs";
import type { Box } from "./rects";
import { listView, type Filter, type ListView, type Row } from "./view";

const gap = 6;
const beside = 12;
const toastTime = 8000;

interface Toast {
  text: string;
  undo: Undo;
  timer: ReturnType<typeof setTimeout>;
}

// The list of every issue of a field, with bulk actions, filters by kind, keyboard control and an undo toast.
export class List {
  readonly el: HTMLElement;
  private open = false;
  private filter: Filter = "all";
  private selected: string | null = null;
  private selectedAt = -1;
  private toast: Toast | null = null;
  private signature = "";
  private view: ListView | null = null;
  private snapshot: Snapshot | null = null;
  private rowsEl: HTMLElement | null = null;
  shortcut = "";

  constructor(private readonly actions: Actions, private readonly changed: () => void) {
    this.el = element("div", "panel");
    this.el.hidden = true;
    this.el.setAttribute("role", "dialog");
  }

  get isOpen(): boolean {
    return this.open;
  }

  show(): void {
    this.open = true;
    this.signature = "";
    this.changed();
  }

  hide(): void {
    if (!this.open) return;
    this.open = false;
    this.selected = null;
    this.selectedAt = -1;
    this.dropToast();
    this.el.hidden = true;
    this.changed();
  }

  typed(): void {
    this.selected = null;
    this.selectedAt = -1;
    this.dropToast();
  }

  update(snapshot: Snapshot, anchor: Box | null): void {
    this.snapshot = snapshot;
    if (!this.open || !snapshot.field) {
      this.el.hidden = true;
      return;
    }
    const view = listView(snapshot.marks.map((m) => m.issue), this.filter, snapshot.progress, snapshot.error);
    this.view = view;
    if (view.kind === "list") this.keepSelection(view.rows);
    else this.selected = null;
    const signature = JSON.stringify([view, this.selected, this.toast?.text ?? null]);
    if (signature !== this.signature) {
      this.signature = signature;
      this.fill(view);
    }
    this.el.hidden = false;
    this.position(snapshot.field, anchor);
  }

  // Handles the keys of the list while it is open, and says whether it used the key.
  key(event: KeyboardEvent): boolean {
    if (!this.open || this.el.hidden) return false;
    const rows = this.view?.kind === "list" ? this.view.rows : [];
    if (event.key === "Escape") {
      this.hide();
      return true;
    }
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      if (rows.length === 0) return true;
      const at = rows.findIndex((r) => r.issue.key === this.selected);
      const next = at === -1 ? (event.key === "ArrowDown" ? 0 : rows.length - 1) : clamp(at + (event.key === "ArrowDown" ? 1 : -1), 0, rows.length - 1);
      this.select(rows[next]!.issue.key, next);
      this.scrollToSelected();
      return true;
    }
    if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
      if (rows.length > 0) this.applyAll(rows);
      return true;
    }
    const chosen = rows.find((r) => r.issue.key === this.selected);
    if (!chosen || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return false;
    if (event.key === "Enter") {
      void this.actions.apply([chosen.issue]);
      return true;
    }
    if (event.key === "Delete") {
      this.actions.ignore([chosen.issue]);
      return true;
    }
    return false;
  }

  private keepSelection(rows: Row[]): void {
    if (this.selected === null) return;
    const at = rows.findIndex((r) => r.issue.key === this.selected);
    if (at !== -1) {
      this.selectedAt = at;
      return;
    }
    const next = rows[Math.min(this.selectedAt, rows.length - 1)];
    this.selected = next?.issue.key ?? null;
  }

  private select(key: string | null, at: number): void {
    this.selected = key;
    this.selectedAt = at;
    this.signature = "";
    this.changed();
  }

  private scrollToSelected(): void {
    queueMicrotask(() => this.rowsEl?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: "nearest" }));
  }

  private say(text: string, undo: Undo | null): void {
    this.dropToast();
    if (!undo) return;
    this.toast = { text, undo, timer: setTimeout(() => this.dropToast(true), toastTime) };
    this.signature = "";
  }

  private dropToast(redraw = false): void {
    if (!this.toast) return;
    clearTimeout(this.toast.timer);
    this.toast = null;
    this.signature = "";
    if (redraw) this.changed();
  }

  private applyAll(rows: Row[]): void {
    const issues = rows.map((r) => r.issue);
    void this.actions.apply(issues).then((undo) => {
      this.say(counted(issues.length, "toast_applied_one", "toast_applied_many"), undo);
      this.changed();
    });
  }

  private fill(view: ListView): void {
    const scroll = this.rowsEl?.scrollTop ?? 0;
    this.rowsEl = null;
    const parts: HTMLElement[] = [];
    if (view.kind === "list") {
      parts.push(this.head(view));
      this.rowsEl = this.rows(view);
      parts.push(this.rowsEl);
    } else {
      parts.push(this.state(view));
    }
    if (view.kind !== "empty") parts.push(this.foot());
    if (view.kind === "list") parts.push(this.keys());
    if (this.toast) parts.push(this.toastEl(this.toast));
    this.el.replaceChildren(...parts);
    if (this.rowsEl) this.rowsEl.scrollTop = scroll;
  }

  private head(view: Extract<ListView, { kind: "list" }>): HTMLElement {
    const head = element("div", "head");
    const titleRow = element("div", "title-row");
    const titles = element("div");
    titles.append(element("h2", "title", view.title));
    if (view.progress) titles.append(element("p", "sub", view.progress));
    const close = button("close", undefined, t("list_close"));
    close.setAttribute("aria-label", t("list_close"));
    close.append(icon(icons.close));
    close.addEventListener("click", () => this.hide());
    titleRow.append(titles, close);
    head.append(titleRow);
    if (view.progress) {
      const bar = element("div", "bar");
      const fill = element("div");
      fill.style.width = `${Math.round(view.ratio * 100)}%`;
      bar.append(fill);
      head.append(bar);
    }
    if (view.rows.length === 0) return head;
    const chips = element("div", "chips");
    for (const chip of view.chips) {
      const el = button("chip");
      el.setAttribute("aria-pressed", String(chip.pressed));
      if (chip.filter !== "all") el.append(element("span", `dot ${chip.filter}`));
      el.append(element("span", "", chip.label), element("span", "n", String(chip.count)));
      el.addEventListener("click", () => {
        this.filter = chip.filter;
        this.select(null, -1);
      });
      chips.append(el);
    }
    const bulk = element("div", "bulk");
    const all = button("all", undefined, t("list_apply_all_title"));
    all.append(icon(icons.check, 16, 2.4), element("span", "", view.applyLabel));
    all.addEventListener("click", () => this.applyAll(view.rows));
    const none = button("none", t("list_ignore_all"));
    none.addEventListener("click", () => {
      const issues = view.rows.map((r) => r.issue);
      this.say(counted(issues.length, "toast_ignored_one", "toast_ignored_many"), this.actions.ignore(issues));
      this.changed();
    });
    bulk.append(all, none);
    head.append(chips, bulk);
    return head;
  }

  private rows(view: Extract<ListView, { kind: "list" }>): HTMLElement {
    const list = element("ul", this.toast ? "rows with-toast" : "rows");
    view.rows.forEach((row, at) => list.append(this.row(row, at)));
    if (view.progress) {
      for (const [first, second] of [["86%", "58%"], ["72%", "64%"], ["80%", "46%"]] as const) {
        const skeleton = element("li", "skeleton");
        skeleton.setAttribute("aria-hidden", "true");
        const lines = element("div");
        const a = element("span");
        a.style.cssText = `width: ${first}; height: 10px`;
        const b = element("span");
        b.style.cssText = `width: ${second}; height: 8px`;
        lines.append(a, b);
        skeleton.append(lines, element("div"));
        list.append(skeleton);
      }
    }
    return list;
  }

  private row(row: Row, at: number): HTMLElement {
    const issue = row.issue;
    const selected = issue.key === this.selected;
    const item = element("li", "row");
    item.setAttribute("aria-selected", String(selected));
    const top = element("div", "top");
    const text = button("text");
    text.setAttribute("aria-expanded", String(selected));
    const sentence = element("span", "sentence");
    sentence.append(element("span", `dot ${issue.kind}`));
    if (row.before) sentence.append(element("span", "ctx", row.before));
    sentence.append(element("del", "", issue.original), document.createTextNode(" "), element("ins", "", issue.suggestion || t("action_remove")));
    if (row.after) sentence.append(element("span", "ctx", row.after));
    text.append(sentence);
    if (issue.reason) text.append(element("span", "why", issue.reason));
    text.addEventListener("click", () => this.select(selected ? null : issue.key, selected ? -1 : at));
    const acts = element("div", "acts");
    const ok = button("ok", undefined, t("list_apply_one", issue.suggestion || t("action_remove")));
    ok.setAttribute("aria-label", ok.title);
    ok.append(icon(icons.check, 17, 2.4));
    ok.addEventListener("click", () => {
      this.selectedAt = at;
      void this.actions.apply([issue]);
    });
    const no = button("no", undefined, t("list_ignore_one", issue.original));
    no.setAttribute("aria-label", no.title);
    no.append(icon(icons.close, 15, 2.2));
    no.addEventListener("click", () => {
      this.selectedAt = at;
      this.actions.ignore([issue]);
    });
    acts.append(ok, no);
    top.append(text, acts);
    item.append(top);
    if (selected) item.append(this.more(row));
    return item;
  }

  private more(row: Row): HTMLElement {
    const more = element("div", "more");
    const tag = element("span", "tag");
    tag.append(element("span", `dot ${row.issue.kind}`), element("span", "", t(`kind_${row.issue.kind}`)));
    more.append(tag);
    const word = row.word;
    if (word) {
      const always = button("quiet link");
      always.append(icon(icons.book, 14), element("span", "", t("list_always", word)));
      always.addEventListener("click", () => void this.learn(row.issue, word));
      more.append(always);
    }
    return more;
  }

  private async learn(issue: Located, word: string): Promise<void> {
    const undo = await this.actions.ignoreAlways(issue);
    this.say(t("toast_learned", word), undo);
    this.changed();
  }

  private state(view: Extract<ListView, { kind: "empty" | "error" }>): HTMLElement {
    const box = element("div", this.toast ? "state with-toast" : "state");
    const badge = element("span", view.kind === "empty" ? "icon good" : "icon bad");
    badge.append(view.kind === "empty" ? icon(icons.check, 22, 2.4) : icon(icons.warning, 22, 2.2));
    box.append(badge, element("h2", "", view.title), element("p", "", view.text));
    if (view.kind === "error") {
      const retry = button("retry", t("list_retry"));
      retry.addEventListener("click", () => this.actions.retry());
      box.append(retry);
    }
    return box;
  }

  private foot(): HTMLElement {
    const foot = element("div", "foot");
    const off = button("quiet");
    off.append(icon(icons.power, 15), element("span", "", t("list_turn_off_site")));
    off.addEventListener("click", () => this.actions.turnOffSite());
    const settings = button("quiet link");
    settings.append(icon(icons.sliders, 15), element("span", "", `${t("list_settings")} ›`));
    settings.addEventListener("click", () => this.actions.openSettings());
    foot.append(off, settings);
    return foot;
  }

  private keys(): HTMLElement {
    const keys = element("div", "keys");
    const hint = (labels: string[], text: string) => {
      const span = element("span");
      labels.forEach((label, i) => {
        if (i > 0) span.append(" ");
        span.append(element("kbd", "", label));
      });
      span.append(` ${text}`);
      keys.append(span);
    };
    hint(["↑", "↓"], t("list_key_choose"));
    hint(["Enter"], t("list_key_apply"));
    hint(["Del"], t("list_key_ignore"));
    hint(["Ctrl+Enter"], t("list_key_all"));
    if (this.shortcut) hint([this.shortcut], t("list_key_open"));
    return keys;
  }

  private toastEl(toast: Toast): HTMLElement {
    const el = element("div", "toast");
    el.setAttribute("role", "status");
    const undo = button("", t("toast_undo"));
    undo.addEventListener("click", () => {
      const run = toast.undo;
      this.dropToast();
      run();
      this.changed();
    });
    el.append(element("span", "", toast.text), undo);
    return el;
  }

  private position(field: Box, anchor: Box | null): void {
    const width = this.el.offsetWidth;
    const height = this.el.offsetHeight;
    let left: number;
    let top = field.top;
    if (field.right + beside + width + gap <= innerWidth) left = field.right + beside;
    else if (field.left - beside - width >= gap) left = field.left - beside - width;
    else {
      const corner = anchor ?? { left: field.right - 24, right: field.right - 4, top: field.bottom - 24, bottom: field.bottom - 4 };
      left = corner.right - width;
      top = corner.top - gap - height > gap ? corner.top - gap - height : corner.bottom + gap;
    }
    place(this.el, clamp(left, gap, innerWidth - width - gap), clamp(top, gap, innerHeight - height - gap));
  }
}
