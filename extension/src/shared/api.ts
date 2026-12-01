import type { CheckResponse, Issue } from "./types";

const timeoutMs = 40_000;

// Turns the answer of the server into what the content script understands.
export function interpret(status: number, body: unknown): CheckResponse {
  const data = (body ?? {}) as { paragraphs?: { issues?: Issue[] }[]; error?: string; resets_at?: string };
  if (status === 200 && Array.isArray(data.paragraphs)) {
    return { ok: true, paragraphs: data.paragraphs.map((p) => (Array.isArray(p.issues) ? p.issues : [])) };
  }
  if (status === 401) return { ok: false, error: "unauthorized" };
  if (status === 429 && data.error === "subscription_limit") {
    return data.resets_at ? { ok: false, error: "subscription_limit", resetsAt: data.resets_at } : { ok: false, error: "subscription_limit" };
  }
  if (status === 429) return { ok: false, error: "rate_limited" };
  if (status === 503 && data.error === "billing_guard") return { ok: false, error: "billing_guard" };
  return { ok: false, error: "check_failed" };
}

// Tells the server to forget what it remembers for a paragraph whose fix the person turned down; a failure is of no consequence.
export async function postForget(serverUrl: string, accessKey: string, paragraph: string, locale: string, original: string): Promise<void> {
  await fetch(new URL("/v1/forget", serverUrl), {
    method: "POST",
    headers: { "Content-Type": "application/json", Authorization: `Bearer ${accessKey}` },
    body: JSON.stringify({ paragraph, locale, original }),
    signal: AbortSignal.timeout(timeoutMs),
    credentials: "omit",
    cache: "no-store",
  }).catch(() => undefined);
}

// Sends the paragraphs to the server, telling an abandoned request apart from an unreachable server.
export async function postCheck(serverUrl: string, accessKey: string, paragraphs: string[], locale: string, signal: AbortSignal): Promise<CheckResponse> {
  let response: Response;
  try {
    response = await fetch(new URL("/v1/check", serverUrl), {
      method: "POST",
      headers: { "Content-Type": "application/json", Authorization: `Bearer ${accessKey}` },
      body: JSON.stringify({ paragraphs, locale }),
      signal: AbortSignal.any([signal, AbortSignal.timeout(timeoutMs)]),
      credentials: "omit",
      cache: "no-store",
    });
  } catch {
    return signal.aborted ? { ok: false, error: "aborted" } : { ok: false, error: "offline" };
  }
  const body: unknown = await response.json().catch(() => null);
  return interpret(response.status, body);
}
