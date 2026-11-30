import type { Located } from "./paragraphs";
import type { Box } from "./rects";
import { overlayCss } from "./styles";

const kindLabels: Record<Located["kind"], string> = { spelling: "Ortografia", grammar: "Gramática", punctuation: "Pontuação" };
const gap = 6;

export interface Mark {
  issue: Located;
  boxes: Box[];
}

export interface Actions {
  apply(issue: Located): void;
  ignore(issue: Located): void;
}

export type BadgeState = { kind: "hidden" } | { kind: "count"; count: number } | { kind: "checking" } | { kind: "error"; message: string };

function element<K extends keyof HTMLElementTagNameMap>(tag: K, className: string, text?: string): HTMLElementTagNameMap[K] {
  const el = document.createElement(tag);
  el.className = className;
  if (text !== undefined) el.textContent = text;
  return el;
}

function place(el: HTMLElement, left: number, top: number): void {
  el.style.left = `${Math.round(left)}px`;
  el.style.top = `${Math.round(top)}px`;
}

// Everything the extension draws on a page: underlines, the badge of the field, the card of one issue and the list of all.
export class Overlay {
  readonly scratch: HTMLElement;
  private readonly host: HTMLElement;
  private readonly lines: HTMLElement;
  private readonly badge: HTMLButtonElement;
  private readonly card: HTMLElement;
  private readonly panel: HTMLElement;
  private marks: Mark[] = [];
  private cardKey: string | null = null;
  private panelOpen = false;
  private badgeState: BadgeState = { kind: "hidden" };
  private field: Box | null = null;
  private panelSignature = "";

  constructor(private readonly actions: Actions) {
    this.host = document.createElement("proofreader-overlay");
    const root = this.host.attachShadow({ mode: "closed" });
    const style = document.createElement("style");
    style.textContent = `${overlayCss}\n[hidden] { display: none !important; }`;
    const layer = element("div", "layer");
    this.scratch = element("div", "scratch");
    this.lines = element("div", "lines");
    this.badge = element("button", "badge");
    this.badge.type = "button";
    this.card = element("div", "card");
    this.panel = element("div", "panel");
    this.badge.hidden = this.card.hidden = this.panel.hidden = true;
    layer.append(this.scratch, this.lines, this.badge, this.card, this.panel);
    root.append(style, layer);
    for (const el of [this.badge, this.card, this.panel]) {
      el.addEventListener("mousedown", (event) => event.preventDefault());
    }
    this.badge.addEventListener("click", () => {
      this.panelOpen = !this.panelOpen;
      this.panelSignature = "";
      this.hideCard();
      this.renderPanel();
    });
  }

  mount(): void {
    if (!this.host.isConnected) document.documentElement.append(this.host);
  }

  get cardOpen(): string | null {
    return this.cardKey;
  }

  draw(marks: Mark[], field: Box | null, badge: BadgeState): void {
    this.mount();
    this.marks = marks;
    this.badgeState = badge;
    this.field = field;
    this.lines.replaceChildren();
    for (const mark of marks) {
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
    this.renderBadge(field);
    if (this.cardKey) {
      const open = marks.find((m) => m.issue.key === this.cardKey);
      if (open && open.boxes.length > 0) this.positionCard(open);
      else this.hideCard();
    }
    if (this.panelOpen) this.renderPanel();
  }

  private renderBadge(field: Box | null): void {
    const state = this.badgeState;
    if (!field || state.kind === "hidden" || (state.kind === "count" && state.count === 0)) {
      this.badge.hidden = true;
      this.panelOpen = false;
      this.panel.hidden = true;
      return;
    }
    this.badge.hidden = false;
    this.badge.className = `badge ${state.kind}`;
    this.badge.textContent = state.kind === "count" ? String(state.count) : state.kind === "checking" ? "···" : "!";
    this.badge.title = state.kind === "error" ? state.message : state.kind === "checking" ? "Corrigindo…" : "Ver todas as correções";
    const height = 20;
    const width = this.badge.offsetWidth || 20;
    const top = field.bottom - field.top < 48 ? (field.top + field.bottom) / 2 - height / 2 : field.bottom - height - 4;
    place(this.badge, field.right - width - 4, top);
  }

  showCard(mark: Mark): void {
    this.cardKey = mark.issue.key;
    this.panelOpen = false;
    this.panel.hidden = true;
    this.card.replaceChildren(...this.describe(mark.issue));
    this.card.hidden = false;
    this.positionCard(mark);
    this.draw(this.marks, this.field, this.badgeState);
  }

  hideCard(): void {
    if (this.cardKey === null) return;
    this.cardKey = null;
    this.card.hidden = true;
  }

  clear(): void {
    this.marks = [];
    this.cardKey = null;
    this.panelOpen = false;
    this.lines.replaceChildren();
    this.badge.hidden = this.card.hidden = this.panel.hidden = true;
  }

  private describe(issue: Located): HTMLElement[] {
    const kind = element("p", "kind", kindLabels[issue.kind]);
    const fix = element("div", "fix");
    const apply = element("button", "apply", issue.suggestion === "" ? "Remover" : issue.suggestion);
    apply.type = "button";
    apply.title = "Aplicar a sugestão";
    apply.addEventListener("click", () => {
      this.hideCard();
      this.actions.apply(issue);
    });
    fix.append(element("span", "original", issue.original), apply);
    const nodes: HTMLElement[] = [kind, fix];
    if (issue.reason) nodes.push(element("p", "reason", issue.reason));
    const actions = element("div", "actions");
    const ignore = element("button", "ignore", "Ignorar");
    ignore.type = "button";
    ignore.addEventListener("click", () => {
      this.hideCard();
      this.actions.ignore(issue);
    });
    actions.append(ignore);
    nodes.push(actions);
    return nodes;
  }

  private positionCard(mark: Mark): void {
    const box = mark.boxes[0];
    if (!box) return;
    const height = this.card.offsetHeight;
    const width = this.card.offsetWidth;
    const below = box.bottom + gap;
    const top = below + height > innerHeight && box.top - gap - height > 0 ? box.top - gap - height : below;
    const left = Math.max(gap, Math.min(box.left, innerWidth - width - gap));
    place(this.card, left, top);
  }

  private renderPanel(): void {
    if (!this.panelOpen || this.badge.hidden) {
      this.panel.hidden = true;
      return;
    }
    const signature = JSON.stringify([this.badgeState, this.marks.map((m) => m.issue.key)]);
    if (signature !== this.panelSignature) {
      this.panelSignature = signature;
      this.fillPanel();
    }
    this.panel.hidden = false;
    const badge = this.badge.getBoundingClientRect();
    const height = this.panel.offsetHeight;
    const width = this.panel.offsetWidth;
    const above = badge.top - gap - height;
    const top = above > gap ? above : badge.bottom + gap;
    place(this.panel, Math.max(gap, Math.min(badge.right - width, innerWidth - width - gap)), top);
  }

  private fillPanel(): void {
    const list = element("ul", "");
    if (this.badgeState.kind === "error") {
      this.panel.replaceChildren(element("p", "message", this.badgeState.message));
    } else if (this.marks.length === 0) {
      this.panel.replaceChildren(element("p", "message", "Corrigindo…"));
    } else {
      for (const mark of this.marks) {
        const item = element("li", "");
        item.append(...this.describe(mark.issue));
        list.append(item);
      }
      this.panel.replaceChildren(list);
    }
  }
}
