import type { CheckError, HelperStatus, Issue } from "./shared/types";

const hostName = "dev.marliere.proofreader";
const idleMs = 10 * 60_000;
const timeoutMs = 40_000;

export interface NativeReply {
  id: string;
  ok: boolean;
  paragraphs?: { issues: Issue[] }[];
  status?: HelperStatus;
  error?: CheckError;
  resets_at?: string;
}

let port: chrome.runtime.Port | null = null;
let idleTimer: ReturnType<typeof setTimeout> | undefined;
const pending = new Map<string, (reply: NativeReply) => void>();

function disconnected(reason: string): CheckError {
  if (/not found/i.test(reason)) return "helper_missing";
  if (/forbidden/i.test(reason)) return "helper_forbidden";
  return "helper_crashed";
}

function connect(): chrome.runtime.Port {
  if (port) return port;
  const opened = chrome.runtime.connectNative(hostName);
  opened.onMessage.addListener((reply: NativeReply) => {
    const settle = pending.get(reply.id);
    if (!settle) return;
    pending.delete(reply.id);
    settle(reply);
  });
  opened.onDisconnect.addListener(() => {
    const error = disconnected(chrome.runtime.lastError?.message ?? "");
    if (port === opened) port = null;
    for (const [id, settle] of pending) settle({ id, ok: false, error });
    pending.clear();
  });
  port = opened;
  return opened;
}

// Closes the helper after a while without requests, so its waiting claude process does not hold memory.
function scheduleIdle(): void {
  clearTimeout(idleTimer);
  idleTimer = setTimeout(() => {
    if (pending.size > 0) return scheduleIdle();
    port?.disconnect();
    port = null;
  }, idleMs);
}

// Sends one request to the helper and waits for the reply with the same id.
export function nativeRequest(message: Record<string, unknown>, signal?: AbortSignal): Promise<NativeReply> {
  const id = crypto.randomUUID();
  return new Promise((resolve) => {
    let opened: chrome.runtime.Port;
    try {
      opened = connect();
    } catch {
      resolve({ id, ok: false, error: "helper_missing" });
      return;
    }
    const timer = setTimeout(() => {
      pending.delete(id);
      resolve({ id, ok: false, error: "check_failed" });
    }, timeoutMs);
    pending.set(id, (reply) => {
      clearTimeout(timer);
      resolve(reply);
    });
    signal?.addEventListener("abort", () => {
      if (pending.has(id)) opened.postMessage({ id, type: "abort" });
    }, { once: true });
    try {
      opened.postMessage({ id, ...message });
    } catch {
      pending.delete(id);
      clearTimeout(timer);
      resolve({ id, ok: false, error: "helper_crashed" });
      return;
    }
    scheduleIdle();
  });
}
