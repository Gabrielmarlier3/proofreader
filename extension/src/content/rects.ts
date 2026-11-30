import type { EditableModel } from "./text-model";

export interface Box {
  left: number;
  top: number;
  right: number;
  bottom: number;
}

export interface Span {
  at: number;
  until: number;
}

const copied = [
  "fontFamily", "fontSize", "fontWeight", "fontStyle", "fontVariant", "fontStretch", "fontKerning", "fontFeatureSettings",
  "letterSpacing", "wordSpacing", "lineHeight", "textTransform", "textIndent", "textAlign", "direction", "tabSize",
  "paddingTop", "paddingRight", "paddingBottom", "paddingLeft",
  "borderTopWidth", "borderRightWidth", "borderBottomWidth", "borderLeftWidth", "wordBreak", "overflowWrap",
] as const;

function innerBox(el: Element): Box {
  const rect = el.getBoundingClientRect();
  const left = rect.left + el.clientLeft;
  const top = rect.top + el.clientTop;
  return { left, top, right: left + el.clientWidth, bottom: top + el.clientHeight };
}

function parentOf(node: Element): Element | null {
  return node.parentElement ?? ((node.getRootNode() as ShadowRoot).host ?? null);
}

// The ancestors of a field that cut off what overflows them, such as a box that scrolls the editor inside it.
export function clippers(el: Element): Element[] {
  const found: Element[] = [];
  for (let node = parentOf(el); node && node !== document.body && node !== document.documentElement; node = parentOf(node)) {
    const style = getComputedStyle(node);
    if (style.overflowX !== "visible" || style.overflowY !== "visible") found.push(node);
  }
  return found;
}

// The part of a field's content area that can be seen: inside the window and every ancestor that clips it, or null when none can.
export function visibleBox(el: Element, clipping: Element[] = []): Box | null {
  let box: Box | null = clip(innerBox(el), { left: 0, top: 0, right: innerWidth, bottom: innerHeight });
  for (const node of clipping) {
    if (!box) return null;
    box = clip(box, innerBox(node));
  }
  return box;
}

export function clip(rect: Box, box: Box): Box | null {
  const clipped = {
    left: Math.max(rect.left, box.left),
    top: Math.max(rect.top, box.top),
    right: Math.min(rect.right, box.right),
    bottom: Math.min(rect.bottom, box.bottom),
  };
  return clipped.right - clipped.left > 0.5 && clipped.bottom - clipped.top > 0.5 ? clipped : null;
}

// Measures where each span of a textarea or input is drawn, with a hidden copy of the field laid out the same way.
export function controlRects(el: HTMLTextAreaElement | HTMLInputElement, spans: Span[], scratch: HTMLElement): Box[][] {
  if (spans.length === 0) return [];
  const style = getComputedStyle(el);
  const rect = el.getBoundingClientRect();
  const mirror = document.createElement("div");
  for (const prop of copied) mirror.style[prop] = style[prop];
  const padX = parseFloat(style.paddingLeft) + parseFloat(style.paddingRight);
  const padY = parseFloat(style.paddingTop) + parseFloat(style.paddingBottom);
  Object.assign(mirror.style, {
    position: "fixed",
    visibility: "hidden",
    pointerEvents: "none",
    left: `${rect.left}px`,
    top: `${rect.top}px`,
    boxSizing: "content-box",
    width: `${Math.max(0, el.clientWidth - padX)}px`,
    borderStyle: "solid",
    borderColor: "transparent",
    overflow: "hidden",
    margin: "0",
  });
  if (el instanceof HTMLInputElement) {
    const height = Math.max(0, el.clientHeight - padY);
    Object.assign(mirror.style, { whiteSpace: "pre", height: `${height}px`, lineHeight: `${height}px`, width: "auto", minWidth: `${Math.max(0, el.clientWidth - padX)}px` });
  } else {
    mirror.style.whiteSpace = "pre-wrap";
  }
  const text = el.value;
  const marks: HTMLSpanElement[] = [];
  let position = 0;
  for (const span of [...spans].sort((a, b) => a.at - b.at)) {
    mirror.append(text.slice(position, span.at));
    const mark = document.createElement("span");
    mark.textContent = text.slice(span.at, span.until);
    mirror.append(mark);
    marks.push(mark);
    position = span.until;
  }
  mirror.append(text.slice(position) + "​");
  scratch.append(mirror);
  const order = [...spans].map((s, i) => ({ s, i })).sort((a, b) => a.s.at - b.s.at);
  const result: Box[][] = spans.map(() => []);
  order.forEach(({ i }, sorted) => {
    const mark = marks[sorted];
    if (!mark) return;
    result[i] = Array.from(mark.getClientRects(), (r) => ({
      left: r.left - el.scrollLeft,
      top: r.top - el.scrollTop,
      right: r.right - el.scrollLeft,
      bottom: r.bottom - el.scrollTop,
    }));
  });
  mirror.remove();
  return result;
}

export function editableRects(model: EditableModel, spans: Span[]): Box[][] {
  return spans.map((span) => {
    const range = model.range(span.at, span.until);
    return range ? Array.from(range.getClientRects(), (r) => ({ left: r.left, top: r.top, right: r.right, bottom: r.bottom })) : [];
  });
}
