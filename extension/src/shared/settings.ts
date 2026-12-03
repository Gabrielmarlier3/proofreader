import { t } from "./i18n";
import type { CheckError, Connection, Status } from "./types";

export interface Settings {
  enabled: boolean;
  disabledSites: string[];
  dictionary: string[];
  typingPause: number;
  autoFix: boolean;
  backend: string;
  connection: Connection | "";
  serverUrl: string;
  accessKey: string;
}

export const defaults: Settings = { enabled: true, disabledSites: [], dictionary: [], typingPause: 1000, autoFix: false, backend: "", connection: "", serverUrl: "", accessKey: "" };

export const pauseLimits = { min: 300, max: 3000, step: 100 };

// Keeps the typing pause inside what the advanced settings offer, falling back to the default.
export function pauseOf(value: unknown): number {
  if (typeof value !== "number" || !Number.isFinite(value)) return defaults.typingPause;
  return Math.min(pauseLimits.max, Math.max(pauseLimits.min, Math.round(value / pauseLimits.step) * pauseLimits.step));
}

// Says how checks reach claude: the local helper, unless a server was set up before the choice existed.
export function connectionOf(settings: Pick<Settings, "connection" | "serverUrl">): Connection {
  if (settings.connection) return settings.connection;
  return settings.serverUrl ? "server" : "local";
}

// Reads the settings, filling what was never saved with the defaults.
export async function loadSettings(): Promise<Settings> {
  const stored = await chrome.storage.local.get(Object.keys(defaults));
  return { ...defaults, ...stored } as Settings;
}

export async function saveSettings(patch: Partial<Settings>): Promise<void> {
  await chrome.storage.local.set(patch);
}

export function siteEnabled(settings: Pick<Settings, "enabled" | "disabledSites">, host: string): boolean {
  return settings.enabled && !settings.disabledSites.includes(host);
}

// Describes the last check in the browser's language, for the popup, the options page and the field badge.
export function describe(status: Pick<Status, "error" | "resetsAt"> | null): string {
  if (!status) return t("status_none");
  if (!status.error) return t("status_ok");
  const text = t(`error_${status.error}`);
  if (status.error === "subscription_limit" && status.resetsAt) {
    const at = new Date(status.resetsAt);
    if (!Number.isNaN(at.getTime())) {
      return t("status_resets", text, at.toLocaleTimeString(chrome.i18n.getUILanguage(), { hour: "2-digit", minute: "2-digit" }));
    }
  }
  return text;
}

const errorTitles: Record<CheckError, string> = {
  offline: "offline",
  unauthorized: "key",
  rate_limited: "limit",
  subscription_limit: "limit",
  billing_guard: "stopped",
  helper_missing: "helper",
  helper_forbidden: "helper",
  helper_crashed: "helper",
  helper_unconfigured: "helper",
  not_logged_in: "login",
  no_subscription: "login",
  backend_missing: "helper",
  not_configured: "setup",
  check_failed: "other",
  aborted: "other",
};

// A short title for why checking stopped, for the list and the popup.
export function titleOf(error: CheckError): string {
  return t(`error_title_${errorTitles[error]}`);
}
