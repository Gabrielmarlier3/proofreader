import { t } from "./i18n";
import type { Connection, Status } from "./types";

export interface Settings {
  enabled: boolean;
  disabledSites: string[];
  dictionary: string[];
  connection: Connection | "";
  serverUrl: string;
  accessKey: string;
}

export const defaults: Settings = { enabled: true, disabledSites: [], dictionary: [], connection: "", serverUrl: "", accessKey: "" };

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
