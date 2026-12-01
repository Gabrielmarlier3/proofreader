import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Checks, type Area } from "../src/cache";
import type { Issue } from "../src/shared/types";

const found: Issue[] = [{ start: 7, end: 13, original: "amanha", suggestion: "amanhã", kind: "spelling", reason: "r" }];

function memoryArea(): Area & { data: Record<string, unknown>; writes: number } {
  const area = {
    data: {} as Record<string, unknown>,
    writes: 0,
    get: async (key: string) => (key in area.data ? { [key]: structuredClone(area.data[key]) } : {}),
    set: async (items: Record<string, unknown>) => {
      area.writes += 1;
      Object.assign(area.data, structuredClone(items));
    },
  };
  return area;
}

describe("Checks", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("forgets a paragraph, here and in what a new service worker reads", async () => {
    const area = memoryArea();
    const first = new Checks(area);
    await first.ready();
    first.set("pt-BR\u0000Eu vou amanha.", found);
    first.delete("pt-BR\u0000Eu vou amanha.");
    expect(first.has("pt-BR\u0000Eu vou amanha.")).toBe(false);
    await vi.advanceTimersByTimeAsync(600);
    const second = new Checks(area);
    await second.ready();
    expect(second.has("pt-BR\u0000Eu vou amanha.")).toBe(false);
  });

  it("comes back in a new service worker with what the last one checked", async () => {
    const area = memoryArea();
    const first = new Checks(area);
    await first.ready();
    first.set("pt-BR\u0000Eu vou amanha.", found);
    first.set("pt-BR\u0000Tudo certo aqui.", []);
    await vi.advanceTimersByTimeAsync(600);
    expect(area.writes).toBe(1);
    const second = new Checks(area);
    await second.ready();
    expect(second.get("pt-BR\u0000Eu vou amanha.")).toEqual(found);
    expect(second.has("pt-BR\u0000Tudo certo aqui.")).toBe(true);
  });

  it("drops the oldest sentence at its limit", async () => {
    const checks = new Checks(memoryArea(), 2);
    await checks.ready();
    checks.set("a", []);
    checks.set("b", []);
    checks.set("a", found);
    checks.set("c", []);
    expect([checks.has("a"), checks.has("b"), checks.has("c")]).toEqual([true, false, true]);
  });

  it("starts empty when the area holds nothing it understands", async () => {
    const area = memoryArea();
    area.data.checks = "broken";
    const checks = new Checks(area);
    await checks.ready();
    expect(checks.has("a")).toBe(false);
  });
});
