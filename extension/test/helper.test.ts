import { describe, expect, it } from "vitest";
import { downloads, localOf, summary, type Situation } from "../src/shared/helper";

const ready = { ok: true, status: { version: "0.2.0", claude: "/usr/bin/claude", login: { loggedIn: true, authMethod: "claude.ai", subscriptionType: "max" } } };

describe("localOf", () => {
  it("tells what the helper of this computer needs", () => {
    expect(localOf(ready)).toEqual({ kind: "ready", version: "0.2.0", plan: "max", backend: "claude" });
    expect(localOf({ ok: false, error: "helper_missing" })).toEqual({ kind: "missing" });
    expect(localOf({ ok: false, error: "helper_forbidden" }).kind).toBe("reinstall");
    expect(localOf({ ok: true, status: { version: "0.2.0", problem: "not_configured" } }).kind).toBe("reinstall");
    expect(localOf({ ok: true, status: { version: "0.2.0", claude: "/x/claude" } })).toMatchObject({ kind: "reinstall", message: "O Claude Code não respondeu em /x/claude." });
    expect(localOf({ ok: true, status: { ...ready.status, login: { loggedIn: false, authMethod: "none" } } }).kind).toBe("signed_out");
    expect(localOf({ ok: true, status: { ...ready.status, login: { loggedIn: true, authMethod: "api_key" } } }).kind).toBe("api_key");
    expect(localOf({ ok: false, error: "helper_crashed" }).kind).toBe("problem");
  });
});

describe("localOf with several AIs", () => {
  const status = {
    version: "0.3.0",
    claude: "/usr/bin/claude",
    login: { loggedIn: true, authMethod: "claude.ai", subscriptionType: "max" },
    backends: [
      { name: "claude" as const, ready: true },
      { name: "codex" as const, ready: false, problem: "signed_out" },
      { name: "antigravity" as const, ready: true },
    ],
  };

  it("answers for the AI picked in the popup", () => {
    expect(localOf({ ok: true, status }, "claude")).toEqual({ kind: "ready", version: "0.3.0", plan: "max", backend: "claude" });
    expect(localOf({ ok: true, status }, "codex")).toEqual({ kind: "signed_out", backend: "codex" });
    expect(localOf({ ok: true, status }, "antigravity")).toEqual({ kind: "ready", version: "0.3.0", plan: undefined, backend: "antigravity" });
  });

  it("falls back to the first ready AI when the one picked is gone", () => {
    expect(localOf({ ok: true, status }, "copilot")).toMatchObject({ kind: "ready", backend: "claude" });
    expect(localOf({ ok: true, status: { ...status, backends: [{ name: "codex" as const, ready: false, problem: "api_key" }] } }, "")).toEqual({ kind: "api_key", backend: "codex" });
  });

  it("names the AI whose sign-in is missing", () => {
    const working: Situation = { enabled: true, siteOff: false, connection: "local", local: { kind: "signed_out", backend: "codex" }, serverSaved: false, last: null };
    expect(summary(working)).toEqual({ text: "Codex (ChatGPT) sem login", tone: "bad" });
  });
});

describe("downloads", () => {
  it("links the release asset of this computer first", () => {
    expect(downloads({ os: "linux", arch: "x86-64" })).toMatchObject({ primary: "linux", linux: expect.stringMatching(/latest\/download\/proofreader-linux-amd64\.tar\.gz$/) });
    expect(downloads({ os: "win", arch: "arm64" })).toMatchObject({ primary: "windows", windows: expect.stringMatching(/proofreader-windows-arm64\.exe$/) });
    expect(downloads(null).windows).toMatch(/proofreader-windows-amd64\.exe$/);
  });
});

describe("summary", () => {
  const working: Situation = { enabled: true, siteOff: false, connection: "local", local: { kind: "ready", version: "0.2.0", plan: "max", backend: "claude" }, serverSaved: false, last: null };

  it("says what stops checking first", () => {
    expect(summary(working)).toEqual({ text: "Funcionando", tone: "good" });
    expect(summary({ ...working, enabled: false }).text).toBe("Correção desligada");
    expect(summary({ ...working, siteOff: true }).text).toBe("Desligada neste site");
    expect(summary({ ...working, local: { kind: "missing" } })).toEqual({ text: "Ajudante não instalado", tone: "bad" });
    expect(summary({ ...working, connection: "server" }).text).toBe("Falta salvar o servidor");
    expect(summary({ ...working, connection: "server", serverSaved: true, last: { error: "offline", at: 0 } }).text).toBe("O servidor está fora de alcance");
    expect(summary({ ...working, last: { error: "subscription_limit", at: 0 } }).text).toMatch(/^O limite da sua assinatura/);
  });
});

describe("pauseOf", () => {
  it("keeps the typing pause between 0.3 s and 3 s, in steps of 0.1 s", async () => {
    const { pauseOf } = await import("../src/shared/settings");
    expect(pauseOf(undefined)).toBe(1000);
    expect(pauseOf(540)).toBe(500);
    expect(pauseOf(50)).toBe(300);
    expect(pauseOf(9000)).toBe(3000);
    expect(pauseOf("2000")).toBe(1000);
  });
});
