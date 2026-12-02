const blocks = new Set([
  "ADDRESS", "ARTICLE", "ASIDE", "BLOCKQUOTE", "DD", "DIV", "DL", "DT", "FIGCAPTION", "FIGURE", "FOOTER", "FORM",
  "H1", "H2", "H3", "H4", "H5", "H6", "HEADER", "HR", "LI", "MAIN", "NAV", "OL", "P", "PRE", "SECTION", "TABLE",
  "TBODY", "TD", "TFOOT", "TH", "THEAD", "TR", "UL",
]);
const skipped = new Set(["SCRIPT", "STYLE", "NOSCRIPT", "TEMPLATE"]);

interface Segment {
  node: Text;
  start: number;
}

// Text of a contenteditable host, with a line break for each block and <br>, mapped back to its text nodes.
export class EditableModel {
  text = "";
  private segments: Segment[] = [];

  constructor(readonly root: HTMLElement) {
    this.walk(root);
    this.text = this.text.replace(/ /g, " ");
  }

  private breakLine(): void {
    if (this.text !== "" && !this.text.endsWith("\n")) this.text += "\n";
  }

  private walk(parent: Node): void {
    for (const child of Array.from(parent.childNodes)) {
      if (child.nodeType === Node.TEXT_NODE) {
        const data = (child as Text).data;
        if (data.trim() === "" && data.includes("\n")) continue;
        this.segments.push({ node: child as Text, start: this.text.length });
        this.text += data;
        continue;
      }
      if (!(child instanceof Element) || skipped.has(child.tagName)) continue;
      if (child.tagName === "BR") {
        this.text += "\n";
        continue;
      }
      if (child.getAttribute("contenteditable") === "false") {
        this.text += child.textContent ?? "";
        continue;
      }
      const block = blocks.has(child.tagName);
      if (block) this.breakLine();
      this.walk(child);
      if (block) this.breakLine();
    }
  }

  // Builds a DOM range for [start, end), or null when an end falls on text that has no node.
  range(start: number, end: number): Range | null {
    const from = this.segments.find((s) => start >= s.start && start < s.start + s.node.length);
    const to = this.segments.find((s) => end > s.start && end <= s.start + s.node.length);
    if (!from || !to) return null;
    const range = this.root.ownerDocument.createRange();
    range.setStart(from.node, start - from.start);
    range.setEnd(to.node, end - to.start);
    return range;
  }

  // Builds a collapsed range at offset, at the end of the text before it when two nodes meet there, or null when no text node holds it.
  caret(offset: number): Range | null {
    const segment = this.segments.find((s) => offset > s.start && offset <= s.start + s.node.length) ?? this.segments.find((s) => offset === s.start);
    if (!segment) return null;
    const range = this.root.ownerDocument.createRange();
    range.setStart(segment.node, offset - segment.start);
    range.collapse(true);
    return range;
  }

  // Converts a DOM point, such as the caret, into an offset of the text.
  offset(node: Node, offset: number): number | null {
    if (!this.root.contains(node)) return null;
    if (node.nodeType === Node.TEXT_NODE) {
      const segment = this.segments.find((s) => s.node === node);
      if (segment) return segment.start + Math.min(offset, segment.node.length);
    }
    const point = this.root.ownerDocument.createRange();
    point.setStart(node, offset);
    for (const segment of this.segments) {
      if (point.comparePoint(segment.node, 0) >= 0) return segment.start;
    }
    return this.text.length;
  }
}
