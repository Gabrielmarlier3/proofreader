import { t } from "./i18n";
import { describe, titleOf } from "./settings";
import type { CheckError, Connection, HelperStatus, Status } from "./types";

export const sourcePage = "https://github.com/Gabrielmarlier3/proofreader";
export const releasePage = `${sourcePage}/releases/latest`;

export interface HelperReply {
  ok: boolean;
  status?: HelperStatus;
  error?: CheckError;
}

export type Local =
  | { kind: "checking" }
  | { kind: "ready"; version: string; plan: string | undefined }
  | { kind: "missing" }
  | { kind: "reinstall"; message: string }
  | { kind: "signed_out" }
  | { kind: "api_key" }
  | { kind: "problem"; message: string };

// What the helper of this computer needs, from its answer to a status request.
export function localOf(reply: HelperReply): Local {
  if (!reply.ok || !reply.status) {
    const error = reply.error ?? "helper_crashed";
    if (error === "helper_missing") return { kind: "missing" };
    if (error === "helper_forbidden" || error === "helper_unconfigured") return { kind: "reinstall", message: describe({ error }) };
    return { kind: "problem", message: describe({ error }) };
  }
  const status = reply.status;
  if (status.problem === "not_configured") return { kind: "reinstall", message: describe({ error: "helper_unconfigured" }) };
  if (!status.login) return { kind: "reinstall", message: t("popup_no_claude", status.claude ?? "claude") };
  if (!status.login.loggedIn) return { kind: "signed_out" };
  if (status.login.authMethod !== "claude.ai") return { kind: "api_key" };
  return { kind: "ready", version: status.version, plan: status.login.subscriptionType };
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
    if (s.local.kind === "signed_out" || s.local.kind === "api_key") return { text: t("popup_status_signed_out"), tone: "bad" };
    if (s.local.kind !== "ready") return { text: titleOf("helper_crashed"), tone: "bad" };
  }
  if (s.connection === "server" && !s.serverSaved) return { text: t("popup_status_unsaved"), tone: "off" };
  const error = s.last?.error;
  if (error && error !== "aborted") {
    return { text: error === "subscription_limit" ? describe({ error, resetsAt: s.last?.resetsAt }) : titleOf(error), tone: "bad" };
  }
  return { text: t("popup_status_ok"), tone: "good" };
}
