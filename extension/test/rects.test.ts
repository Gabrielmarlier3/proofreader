import { describe, expect, it } from "vitest";
import { clippers, visibleBox } from "../src/content/rects";

function laidOut(el: HTMLElement, left: number, top: number, width: number, height: number): HTMLElement {
  el.getBoundingClientRect = () => ({ left, top, right: left + width, bottom: top + height, width, height, x: left, y: top, toJSON: () => ({}) });
  for (const [name, value] of [["clientLeft", 0], ["clientTop", 0], ["clientWidth", width], ["clientHeight", height]] as const) {
    Object.defineProperty(el, name, { value, configurable: true });
  }
  return el;
}

describe("visibleBox", () => {
  it("keeps only the part of an editor its scrolling box shows", () => {
    document.body.innerHTML = '<div id="wrap" style="overflow-y: auto"><div><div id="lex" contenteditable="true"></div></div></div>';
    const wrap = laidOut(document.getElementById("wrap")!, 100, 500, 600, 150);
    const lex = laidOut(document.getElementById("lex")!, 100, 300, 600, 400);
    expect(clippers(lex)).toEqual([wrap]);
    expect(visibleBox(lex, clippers(lex))).toEqual({ left: 100, top: 500, right: 700, bottom: 650 });
  });

  it("stops at the window, and says when nothing of the field shows", () => {
    document.body.innerHTML = '<textarea id="ta"></textarea>';
    const ta = laidOut(document.getElementById("ta")!, 900, 600, 400, 300);
    expect(visibleBox(ta, clippers(ta))).toEqual({ left: 900, top: 600, right: innerWidth, bottom: innerHeight });
    laidOut(ta, 10, innerHeight + 50, 400, 100);
    expect(visibleBox(ta)).toBeNull();
  });
});
