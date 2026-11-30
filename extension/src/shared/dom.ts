const svgNS = "http://www.w3.org/2000/svg";

export const icons = {
  check: ["M5 12.5l4.5 4.5L19 7.5"],
  close: ["M6 6l12 12M18 6L6 18"],
  book: ["M5 4.5h10.5a3 3 0 0 1 3 3V20H8a3 3 0 0 1-3-3z", "M5 17a3 3 0 0 1 3-3h10.5"],
  power: ["M12 3.5v8", "M7.2 6.5a7 7 0 1 0 9.6 0"],
  sliders: ["M4 7h10M18 7h2M4 17h4M12 17h8", "M14 7a2 2 0 1 0 4 0a2 2 0 1 0-4 0", "M8 17a2 2 0 1 0 4 0a2 2 0 1 0-4 0"],
  warning: ["M12 8v5", "M12 16.5v.5", "M10.3 4.2L2.8 17.5A2 2 0 0 0 4.5 20.5h15a2 2 0 0 0 1.7-3L13.7 4.2a2 2 0 0 0-3.4 0z"],
  notice: ["M12 8v5", "M12 16.5v.5", "M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0"],
  download: ["M12 4v11", "M7.5 10.5L12 15l4.5-4.5", "M5 19.5h14"],
  person: ["M8.5 8.5a3.5 3.5 0 1 0 7 0a3.5 3.5 0 1 0-7 0", "M5 20a7 7 0 0 1 14 0"],
  wait: ["M12 7v5l3 2", "M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0"],
};

export function element<K extends keyof HTMLElementTagNameMap>(tag: K, className = "", text?: string): HTMLElementTagNameMap[K] {
  const el = document.createElement(tag);
  if (className) el.className = className;
  if (text !== undefined) el.textContent = text;
  return el;
}

export function button(className: string, text?: string, title?: string): HTMLButtonElement {
  const el = element("button", className, text);
  el.type = "button";
  if (title) el.title = title;
  return el;
}

// Draws one of the line icons of the extension at size pixels.
export function icon(paths: string[], size = 16, width = 2): SVGSVGElement {
  const svg = document.createElementNS(svgNS, "svg");
  for (const [name, value] of [["width", size], ["height", size], ["viewBox", "0 0 24 24"], ["fill", "none"], ["stroke", "currentColor"],
    ["stroke-width", width], ["stroke-linecap", "round"], ["stroke-linejoin", "round"], ["aria-hidden", "true"]] as const) {
    svg.setAttribute(name, String(value));
  }
  for (const d of paths) {
    const path = document.createElementNS(svgNS, "path");
    path.setAttribute("d", d);
    svg.append(path);
  }
  return svg;
}

export function place(el: HTMLElement, left: number, top: number): void {
  el.style.left = `${Math.round(left)}px`;
  el.style.top = `${Math.round(top)}px`;
}

export function clamp(value: number, low: number, high: number): number {
  return Math.max(low, Math.min(value, Math.max(low, high)));
}
