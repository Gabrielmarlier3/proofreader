import { describe as group, expect, it } from "vitest";
import { interpret } from "../src/shared/api";
import { describe, siteEnabled } from "../src/shared/settings";

group("interpret", () => {
  it("returns the issues of each paragraph", () => {
    const issue = { start: 16, end: 22, original: "amanha", suggestion: "amanhã", kind: "spelling", reason: "Leva til." };
    expect(interpret(200, { paragraphs: [{ issues: [issue] }, { issues: [] }] })).toEqual({ ok: true, paragraphs: [[issue], []] });
  });

  it("names each refusal of the server", () => {
    expect(interpret(401, { error: "unauthorized" })).toEqual({ ok: false, error: "unauthorized" });
    expect(interpret(429, { error: "rate_limited" })).toEqual({ ok: false, error: "rate_limited" });
    expect(interpret(429, { error: "subscription_limit", resets_at: "2026-11-30T15:00:00Z" })).toEqual({
      ok: false, error: "subscription_limit", resetsAt: "2026-11-30T15:00:00Z",
    });
    expect(interpret(503, { error: "billing_guard" })).toEqual({ ok: false, error: "billing_guard" });
    expect(interpret(502, { error: "check_failed" })).toEqual({ ok: false, error: "check_failed" });
    expect(interpret(200, null)).toEqual({ ok: false, error: "check_failed" });
  });
});

group("settings", () => {
  it("turns the extension off globally or for one site", () => {
    expect(siteEnabled({ enabled: true, disabledSites: [] }, "mail.google.com")).toBe(true);
    expect(siteEnabled({ enabled: true, disabledSites: ["mail.google.com"] }, "mail.google.com")).toBe(false);
    expect(siteEnabled({ enabled: false, disabledSites: [] }, "mail.google.com")).toBe(false);
  });

  it("explains the last check in Portuguese", () => {
    expect(describe(null)).toBe("Nenhuma correção feita ainda.");
    expect(describe({ error: null })).toBe("Funcionando.");
    expect(describe({ error: "offline" })).toBe("O servidor não respondeu. Confira o endereço e a sua rede.");
    expect(describe({ error: "subscription_limit", resetsAt: "2026-11-30T15:00:00Z" })).toMatch(/Volta às \d{2}:\d{2}\.$/);
  });
});
