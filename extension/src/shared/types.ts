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
  | "aborted"
  | "helper_missing"
  | "helper_forbidden"
  | "helper_crashed"
  | "helper_unconfigured"
  | "not_logged_in"
  | "no_subscription"
  | "backend_missing";

export type Backend = "claude" | "codex" | "copilot" | "antigravity";

export interface BackendState {
  name: Backend;
  ready: boolean;
  problem?: string;
}

export type Connection = "local" | "server";

export interface HelperStatus {
  version: string;
  claude?: string;
  claude_config_dir?: string;
  login?: { loggedIn: boolean; authMethod: string; subscriptionType?: string };
  problem?: string;
  backends?: BackendState[];
}

export type CheckResponse = { ok: true; paragraphs: Issue[][] } | { ok: false; error: CheckError; resetsAt?: string };

export type Message =
  | { type: "check"; requestId: string; paragraphs: string[] }
  | { type: "abort"; requestId: string }
  | { type: "forget"; paragraph: string; original: string }
  | { type: "count"; count: number }
  | { type: "ping" }
  | { type: "helper-status" }
  | { type: "open-settings" }
  | { type: "open-list" }
  | { type: "shortcut" };

export interface Status {
  error: CheckError | null;
  resetsAt?: string;
  at: number;
}
