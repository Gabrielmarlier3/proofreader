export type Kind = "spelling" | "grammar" | "punctuation";

export interface Issue {
  start: number;
  end: number;
  original: string;
  suggestion: string;
  kind: Kind;
  reason: string;
}

export type CheckError =
  | "not_configured"
  | "offline"
  | "unauthorized"
  | "rate_limited"
  | "subscription_limit"
  | "billing_guard"
  | "check_failed"
  | "aborted";

export type CheckResponse = { ok: true; paragraphs: Issue[][] } | { ok: false; error: CheckError; resetsAt?: string };

export type Message =
  | { type: "check"; requestId: string; paragraphs: string[] }
  | { type: "abort"; requestId: string }
  | { type: "count"; count: number }
  | { type: "ping" };

export interface Status {
  error: CheckError | null;
  resetsAt?: string;
  at: number;
}
