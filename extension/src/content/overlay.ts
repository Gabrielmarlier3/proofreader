import { t } from "../shared/i18n";
import { button, clamp, element, icon, icons, place } from "../shared/dom";
import { List } from "./list";
import type { Actions, Mark, Snapshot } from "./model";
import { wordOf, type Located } from "./paragraphs";
import type { Box } from "./rects";
import { overlayCss } from "./styles";

const gap = 6;
const hoverOpens = 250;
const hoverCloses = 300;
const fixedPrefix = "fixed:";

const empty: Snapshot = { marks: [], fixes: [], field: null, badge: { kind: "hidden" }, progress: { checked: 0, total: 0, checking: false }, error: null };

// Everything the extension draws on a page: underlines, the badge of the field, the card of one issue and the list of all.
export class Overlay {
  readonly scratch: HTMLElement;
  private readonly host: HTMLElement;
  private readonly lines: HTMLElement;
  private readonly badge: HTMLButtonElement;
  private readonly wave: HTMLElement;
  private readonly tick: SVGSVGElement;
  private readonly card: HTMLElement;
  private readonly list: List;
  private snapshot: Snapshot = empty;
  private cardKey: string | null = null;
  private hovered: string | null = null;
  private hoverTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(private readonly actions: Actions, redraw: () => void) {
    this.host = document.createElement("proofreader-overlay");
    const root = this.host.attachShadow({ mode: "closed" });
    const style = document.createElement("style");
    style.textContent = overlayCss;
    const layer = element("div", "layer");
    this.scratch = element("div", "scratch");
    this.lines = element("div", "lines");
    this.badge = button("badge");
    this.wave = element("span", "wave");
    this.wave.append(element("i"), element("i"), element("i"));
    this.tick = icon(icons.check, 12, 3);
    this.card = element("div", "card");
    this.list = new List(actions, redraw);
    this.badge.hidden = this.card.hidden = true;
    layer.append(this.scratch, this.lines, this.badge, this.card, this.list.el);
    root.append(style, layer);
    for (const el of [this.badge, this.card, this.list.el]) {
      el.addEventListener("mousedown", (event) => event.preventDefault());
    }
    this.card.addEventListener("mouseleave", () => this.hoverFix(null));
    this.badge.addEventListener("click", () => {
      if (this.snapshot.badge.kind === "clean") return;
      this.hideCard();
      if (this.list.isOpen) this.list.hide();
      else this.list.show();
    });
  }

  get element(): HTMLElement {
    return this.host;
  }

  get cardOpen(): string | null {
    return this.cardKey;
  }

  get listOpen(): boolean {
    return this.list.isOpen;
  }

  get hoveringFix(): boolean {
    return this.hovered !== null;
  }

  mount(): void {
    if (!this.host.isConnected) document.documentElement.append(this.host);
  }

  draw(snapshot: Snapshot): void {
    this.mount();
    this.snapshot = snapshot;
    this.lines.replaceChildren();
    for (const mark of snapshot.fixes) {
      for (const box of mark.boxes) {
        if (fixedPrefix + mark.issue.key === this.cardKey) {
          const highlight = element("div", "mark fixed");
          place(highlight, box.left, box.top);
          highlight.style.width = `${box.right - box.left}px`;
          highlight.style.height = `${box.bottom - box.top}px`;
          this.lines.append(highlight);
        }
        const line = element("div", "line fixed");
        place(line, box.left, box.bottom - 2);
        line.style.width = `${box.right - box.left}px`;
        this.lines.append(line);
      }
    }
    for (const mark of snapshot.marks) {
      for (const box of mark.boxes) {
        if (mark.issue.key === this.cardKey) {
          const highlight = element("div", "mark");
          place(highlight, box.left, box.top);
          highlight.style.width = `${box.right - box.left}px`;
          highlight.style.height = `${box.bottom - box.top}px`;
          this.lines.append(highlight);
        }
        const line = element("div", `line ${mark.issue.kind}`);
        place(line, box.left, box.bottom - 2);
        line.style.width = `${box.right - box.left}px`;
        this.lines.append(line);
      }
    }
    this.renderBadge();
    if (this.cardKey) {
      const open = snapshot.marks.find((m) => m.issue.key === this.cardKey) ?? snapshot.fixes.find((m) => fixedPrefix + m.issue.key === this.cardKey);
      if (open && open.boxes.length > 0 && !this.list.isOpen) this.positionCard(open);
      else this.hideCard();
    }
    this.list.update(snapshot, this.badge.hidden ? null : this.badge.getBoundingClientRect());
  }

  private renderBadge(): void {
    const { badge: state, field } = this.snapshot;
    if (!field || state.kind === "hidden" || (state.kind === "count" && state.count === 0)) {
      this.badge.hidden = true;
      return;
    }
    this.badge.hidden = false;
    this.badge.className = `badge ${state.kind}`;
    if (state.kind === "checking") {
      if (this.badge.firstChild !== this.wave) this.badge.replaceChildren(this.wave);
    } else if (state.kind === "clean") {
      if (this.badge.firstChild !== this.tick) this.badge.replaceChildren(this.tick);
    } else {
      this.badge.textContent = state.kind === "count" ? String(state.count) : "!";
    }
    this.badge.title = state.kind === "error" ? state.message : state.kind === "checking" ? t("badge_checking") : state.kind === "clean" ? t("badge_clean") : t("badge_open_list");
    const height = 20;
    const width = this.badge.offsetWidth || 20;
    const top = field.bottom - field.top < 48 ? (field.top + field.bottom) / 2 - height / 2 : field.bottom - height - 4;
    place(this.badge, clamp(field.right - width - 4, 4, innerWidth - width - 4), clamp(top, 4, innerHeight - height - 4));
  }

  showCard(mark: Mark): void {
    if (this.list.isOpen) return;
    this.cardKey = mark.issue.key;
    this.card.replaceChildren(...this.describe(mark.issue));
    this.card.hidden = false;
    this.positionCard(mark);
    this.draw(this.snapshot);
  }

  showFixCard(mark: Mark): void {
    if (this.list.isOpen || this.cardKey === fixedPrefix + mark.issue.key) return;
    this.cardKey = fixedPrefix + mark.issue.key;
    this.card.replaceChildren(...this.describeFix(mark.issue));
    this.card.hidden = false;
    this.positionCard(mark);
    this.draw(this.snapshot);
  }

  // Opens the card of an automatic fix the pointer rests on and closes it once the pointer leaves; undefined is the card itself.
  hoverFix(mark: Mark | null | undefined): void {
    if (mark === undefined) {
      clearTimeout(this.hoverTimer);
      return;
    }
    const key = mark ? fixedPrefix + mark.issue.key : null;
    if (key === this.hovered) return;
    clearTimeout(this.hoverTimer);
    if (mark) {
      this.hovered = key;
      if (this.cardKey === key) return;
      this.hoverTimer = setTimeout(() => this.showFixCard(mark), hoverOpens);
      return;
    }
    const opened = this.hovered;
    this.hovered = null;
    if (opened !== null && this.cardKey === opened) {
      this.hoverTimer = setTimeout(() => {
        if (this.cardKey === opened) {
          this.hideCard();
          this.draw(this.snapshot);
        }
      }, hoverCloses);
    }
  }

  hideCard(): void {
    if (this.cardKey === null) return;
    this.cardKey = null;
    this.card.hidden = true;
  }

  openList(): void {
    this.hideCard();
    this.list.show();
  }

  set shortcut(keys: string) {
    this.list.shortcut = keys;
  }

  closeList(): void {
    this.list.hide();
  }

  typed(): void {
    this.list.typed();
  }

  key(event: KeyboardEvent): boolean {
    return this.list.key(event);
  }

  clear(): void {
    this.snapshot = empty;
    this.cardKey = null;
    this.list.hide();
    this.lines.replaceChildren();
    this.badge.hidden = this.card.hidden = true;
    this.list.update(empty, null);
  }

  private describe(issue: Located): HTMLElement[] {
    const tag = element("span", "tag");
    tag.append(element("span", `dot ${issue.kind}`), element("span", "", t(`kind_${issue.kind}`)));
    const fix = element("div", "fix");
    const apply = button("apply", issue.suggestion === "" ? t("action_remove") : issue.suggestion, t("action_apply_title"));
    apply.addEventListener("click", () => {
      this.hideCard();
      void this.actions.apply([issue]);
    });
    fix.append(element("del", "", issue.original), apply);
    const nodes: HTMLElement[] = [tag, fix];
    if (issue.reason) nodes.push(element("p", "reason", issue.reason));
    const actions = element("div", "actions");
    const word = wordOf(issue);
    if (word) {
      const always = button("quiet link");
      always.append(icon(icons.book, 14), element("span", "", t("list_always", word)));
      always.addEventListener("click", () => {
        this.hideCard();
        void this.actions.ignoreAlways(issue);
      });
      actions.append(always);
    }
    const ignore = button("quiet", t("action_ignore"));
    ignore.addEventListener("click", () => {
      this.hideCard();
      this.actions.ignore([issue]);
    });
    actions.append(ignore);
    nodes.push(actions);
    return nodes;
  }

  private describeFix(mark: Located): HTMLElement[] {
    const tag = element("span", "tag");
    tag.append(element("span", "dot fixed"), element("span", "", t("fixed_title")));
    const fix = element("div", "fix");
    fix.append(element("del", "", mark.suggestion), element("span", "arrow", "→"), element("ins", "", mark.original));
    const nodes: HTMLElement[] = [tag, fix];
    if (mark.reason) nodes.push(element("p", "reason", mark.reason));
    const actions = element("div", "actions");
    const keep = button("quiet", t("action_keep"));
    keep.addEventListener("click", () => {
      this.hideCard();
      this.actions.keepFix(mark);
    });
    const undo = button("apply", t("action_undo_fix"));
    undo.addEventListener("click", () => {
      this.hideCard();
      void this.actions.undoFix(mark);
    });
    actions.append(keep, undo);
    nodes.push(actions);
    return nodes;
  }

  private positionCard(mark: Mark): void {
    const box: Box | undefined = mark.boxes[0];
    if (!box) return;
    const height = this.card.offsetHeight;
    const width = this.card.offsetWidth;
    const below = box.bottom + gap;
    const top = below + height > innerHeight && box.top - gap - height > 0 ? box.top - gap - height : below;
    const left = Math.max(gap, Math.min(box.left, innerWidth - width - gap));
    place(this.card, left, top);
  }
}
