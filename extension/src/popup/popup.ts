import { localizePage } from "../shared/i18n";
import { connectionOf, describe, loadSettings, saveSettings } from "../shared/settings";
import type { Status } from "../shared/types";

const enabled = document.getElementById("enabled") as HTMLInputElement;
const siteRow = document.getElementById("site-row") as HTMLElement;
const siteName = document.getElementById("site-name") as HTMLElement;
const site = document.getElementById("site") as HTMLInputElement;
const status = document.getElementById("status") as HTMLElement;
const reload = document.getElementById("reload") as HTMLElement;

// Fills the popup with the switches of the current tab and the result of the last check.
async function show(): Promise<void> {
  const settings = await loadSettings();
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  let host = "";
  try {
    const url = new URL(tab?.url ?? "");
    if (url.protocol === "http:" || url.protocol === "https:") host = url.hostname;
  } catch {
    host = "";
  }
  enabled.checked = settings.enabled;
  siteRow.hidden = host === "";
  siteName.textContent = host;
  site.checked = !settings.disabledSites.includes(host);
  site.disabled = !settings.enabled;

  if (host && tab?.id !== undefined && settings.enabled && !settings.disabledSites.includes(host)) {
    reload.hidden = await chrome.tabs.sendMessage(tab.id, { type: "ping" }).then(() => true, () => false);
  }

  const { status: last } = (await chrome.storage.session.get("status")) as { status?: Status };
  const unconfigured = connectionOf(settings) === "server" && (!settings.serverUrl || !settings.accessKey);
  status.textContent = unconfigured ? describe({ error: "not_configured" }) : describe(last ?? null);
  status.classList.toggle("error", unconfigured || Boolean(last?.error));

  enabled.onchange = async () => {
    await saveSettings({ enabled: enabled.checked });
    site.disabled = !enabled.checked;
  };
  site.onchange = async () => {
    const current = (await loadSettings()).disabledSites.filter((h) => h !== host);
    await saveSettings({ disabledSites: site.checked ? current : [...current, host] });
  };
}

localizePage();
void show();
