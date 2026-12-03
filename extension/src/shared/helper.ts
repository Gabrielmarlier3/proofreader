import { t } from "./i18n";
import { describe, titleOf } from "./settings";
import type { BackendState, CheckError, Connection, HelperStatus, Status } from "./types";

export const sourcePage = "https://github.com/Gabrielmarlier3/proofreader";
export const releasePage = `${sourcePage}/releases/latest`;

export interface HelperReply {
  ok: boolean;
  status?: HelperStatus;
  error?: CheckError;
}

export type Local =
  | { kind: "checking" }
  | { kind: "ready"; version: string; plan: string | undefined; backend: string }
  | { kind: "missing" }
  | { kind: "reinstall"; message: string }
  | { kind: "signed_out"; backend: string }
  | { kind: "api_key"; backend: string }
  | { kind: "problem"; message: string };

export const backendNames: Record<string, string> = {
  claude: "Claude Code",
  codex: "Codex (ChatGPT)",
  copilot: "Copilot",
  antigravity: "Antigravity (Gemini)",
};

// The commands that sign each tool in, typed one after the other.
export const signInCommands: Record<string, string[]> = {
  claude: ["claude", "/login"],
  codex: ["codex login"],
  copilot: ["copilot login"],
  antigravity: ["agy"],
};

export const experimental = new Set(["antigravity"]);

// The backend that answers: the one picked when the helper has it, else the first ready one, else the first one.
export function chosen(choices: BackendState[], wanted: string): BackendState | undefined {
  return choices.find((c) => c.name === wanted) ?? choices.find((c) => c.ready) ?? choices[0];
}

// What the helper of this computer needs, from its answer to a status request, for the backend picked in the popup.
export function localOf(reply: HelperReply, wanted = ""): Local {
  if (!reply.ok || !reply.status) {
    const error = reply.error ?? "helper_crashed";
    if (error === "helper_missing") return { kind: "missing" };
    if (error === "helper_forbidden" || error === "helper_unconfigured") return { kind: "reinstall", message: describe({ error }) };
    return { kind: "problem", message: describe({ error }) };
  }
  const status = reply.status;
  if (status.problem === "not_configured") return { kind: "reinstall", message: describe({ error: "helper_unconfigured" }) };
  const state = chosen(status.backends ?? [], wanted);
  if (state) {
    const name = backendNames[state.name] ?? state.name;
    if (state.problem === "signed_out") return { kind: "signed_out", backend: state.name };
    if (state.problem === "api_key") return { kind: "api_key", backend: state.name };
    if (state.problem === "unavailable") return { kind: "reinstall", message: t("popup_no_claude", name) };
    if (!state.ready) return { kind: "problem", message: t("popup_backend_unsupported", name) };
    return { kind: "ready", version: status.version, plan: state.name === "claude" ? status.login?.subscriptionType : undefined, backend: state.name };
  }
  if (!status.login) return { kind: "reinstall", message: t("popup_no_claude", status.claude ?? "claude") };
  if (!status.login.loggedIn) return { kind: "signed_out", backend: "claude" };
  if (status.login.authMethod !== "claude.ai") return { kind: "api_key", backend: "claude" };
  return { kind: "ready", version: status.version, plan: status.login.subscriptionType, backend: "claude" };
}

// The release assets of the helper for Windows and Linux, picking arm64 when this computer is one.
export function downloads(platform: { os: string; arch: string } | null): { windows: string; linux: string; primary: "windows" | "linux" } {
  const arm = platform?.arch === "arm64";
  return {
    windows: `${releasePage}/download/proofreader-windows-${arm && platform?.os === "win" ? "arm64" : "amd64"}.exe`,
    linux: `${releasePage}/download/proofreader-linux-${arm && platform?.os === "linux" ? "arm64" : "amd64"}.tar.gz`,
    primary: platform?.os === "linux" ? "linux" : "windows",
  };
}

export interface Situation {
  enabled: boolean;
  siteOff: boolean;
  connection: Connection;
  local: Local | null;
  serverSaved: boolean;
  last: Status | null;
}

// The one line at the bottom of the popup that says whether checking works here.
export function summary(s: Situation): { text: string; tone: "good" | "bad" | "off" } {
  if (!s.enabled) return { text: t("popup_status_off"), tone: "off" };
  if (s.siteOff) return { text: t("popup_status_site_off"), tone: "off" };
  if (s.connection === "local" && s.local) {
    if (s.local.kind === "checking") return { text: t("popup_status_checking"), tone: "off" };
    if (s.local.kind === "missing") return { text: t("popup_status_helper_missing"), tone: "bad" };
    if (s.local.kind === "signed_out" || s.local.kind === "api_key") return { text: t("popup_status_signed_out", backendNames[s.local.backend] ?? s.local.backend), tone: "bad" };
    if (s.local.kind !== "ready") return { text: titleOf("helper_crashed"), tone: "bad" };
  }
  if (s.connection === "server" && !s.serverSaved) return { text: t("popup_status_unsaved"), tone: "off" };
  const error = s.last?.error;
  if (error && error !== "aborted") {
    return { text: error === "subscription_limit" ? describe({ error, resetsAt: s.last?.resetsAt }) : titleOf(error), tone: "bad" };
  }
  return { text: t("popup_status_ok"), tone: "good" };
}
