import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { connectionOf } from "../src/shared/settings";

type Listener<T> = (value: T) => void;

class FakePort {
  sent: Record<string, unknown>[] = [];
  private messageListeners: Listener<unknown>[] = [];
  private disconnectListeners: Listener<void>[] = [];
  onMessage = { addListener: (fn: Listener<unknown>) => this.messageListeners.push(fn) };
  onDisconnect = { addListener: (fn: Listener<void>) => this.disconnectListeners.push(fn) };
  postMessage(message: Record<string, unknown>) {
    this.sent.push(message);
  }
  disconnect() {}
  reply(message: unknown) {
    this.messageListeners.forEach((fn) => fn(message));
  }
  drop() {
    this.disconnectListeners.forEach((fn) => fn());
  }
}

let ports: FakePort[] = [];
const runtime = { connectNative: vi.fn(() => { const port = new FakePort(); ports.push(port); return port; }), lastError: undefined as { message: string } | undefined };

beforeEach(() => {
  ports = [];
  runtime.lastError = undefined;
  vi.stubGlobal("chrome", { runtime });
  vi.resetModules();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("nativeRequest", () => {
  it("matches each reply to its request by id", async () => {
    const { nativeRequest } = await import("../src/native");
    const first = nativeRequest({ type: "check", paragraphs: ["a"] });
    const second = nativeRequest({ type: "status" });
    const [port] = ports;
    expect(ports).toHaveLength(1);
    const [one, two] = port!.sent;
    port!.reply({ id: two!.id, ok: true, status: { version: "0.1.0" } });
    port!.reply({ id: one!.id, ok: true, paragraphs: [{ issues: [] }] });
    expect((await second).status?.version).toBe("0.1.0");
    expect((await first).paragraphs).toEqual([{ issues: [] }]);
  });

  it("names the reason the helper went away", async () => {
    const { nativeRequest } = await import("../src/native");
    const missing = nativeRequest({ type: "status" });
    runtime.lastError = { message: "Specified native messaging host not found." };
    ports[0]!.drop();
    expect((await missing).error).toBe("helper_missing");

    const forbidden = nativeRequest({ type: "status" });
    runtime.lastError = { message: "Access to the specified native messaging host is forbidden." };
    ports[1]!.drop();
    expect((await forbidden).error).toBe("helper_forbidden");

    const crashed = nativeRequest({ type: "status" });
    runtime.lastError = { message: "Native host has exited." };
    ports[2]!.drop();
    expect((await crashed).error).toBe("helper_crashed");
  });

  it("tells the helper to abort a check the page no longer needs", async () => {
    const { nativeRequest } = await import("../src/native");
    const controller = new AbortController();
    const pending = nativeRequest({ type: "check", paragraphs: ["a"] }, controller.signal);
    const id = ports[0]!.sent[0]!.id;
    controller.abort();
    expect(ports[0]!.sent[1]).toEqual({ id, type: "abort" });
    ports[0]!.reply({ id, ok: false, error: "aborted" });
    expect((await pending).error).toBe("aborted");
  });
});

describe("connectionOf", () => {
  it("defaults to this computer but keeps a server set up before the choice existed", () => {
    expect(connectionOf({ connection: "", serverUrl: "" })).toBe("local");
    expect(connectionOf({ connection: "", serverUrl: "https://server" })).toBe("server");
    expect(connectionOf({ connection: "local", serverUrl: "https://server" })).toBe("local");
  });
});
