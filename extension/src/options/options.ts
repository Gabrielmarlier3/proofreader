import { localizePage, t } from "../shared/i18n";
import { connectionOf, describe, loadSettings, saveSettings } from "../shared/settings";
import type { CheckError, CheckResponse, Connection, HelperStatus } from "../shared/types";

const form = document.getElementById("server") as HTMLFormElement;
const serverUrl = document.getElementById("server-url") as HTMLInputElement;
const accessKey = document.getElementById("access-key") as HTMLInputElement;
const test = document.getElementById("test") as HTMLButtonElement;
const serverStatus = document.getElementById("server-status") as HTMLElement;
const sites = document.getElementById("sites") as HTMLUListElement;
const localPanel = document.getElementById("local-panel") as HTMLElement;
const serverPanel = document.getElementById("server-panel") as HTMLElement;
const helperStatus = document.getElementById("helper-status") as HTMLElement;
const recheck = document.getElementById("recheck") as HTMLButtonElement;
const radios = Array.from(document.querySelectorAll<HTMLInputElement>('input[name="connection"]'));
const noSites = document.getElementById("no-sites") as HTMLElement;

function say(text: string, error: boolean): void {
  serverStatus.textContent = text;
  serverStatus.classList.toggle("error", error);
}

function originOf(value: string): string | null {
  try {
    const url = new URL(value.trim());
    return url.protocol === "https:" ? url.origin : null;
  } catch {
    return null;
  }
}

async function showSites(): Promise<void> {
  const { disabledSites } = await loadSettings();
  noSites.hidden = disabledSites.length > 0;
  sites.replaceChildren(
    ...disabledSites.map((host) => {
      const item = document.createElement("li");
      const name = document.createElement("span");
      name.textContent = host;
      const remove = document.createElement("button");
      remove.type = "button";
      remove.textContent = t("options_turn_on");
      remove.onclick = async () => {
        const current = (await loadSettings()).disabledSites;
        await saveSettings({ disabledSites: current.filter((h) => h !== host) });
        await showSites();
      };
      item.append(name, remove);
      return item;
    }),
  );
}

form.onsubmit = (event) => {
  event.preventDefault();
  const origin = originOf(serverUrl.value);
  if (!origin) {
    say(t("options_https"), true);
    return;
  }
  void chrome.permissions.request({ origins: [`${origin}/*`] }).then(async (granted) => {
    if (!granted) {
      say(t("options_permission"), true);
      return;
    }
    await saveSettings({ serverUrl: origin, accessKey: accessKey.value.trim() });
    serverUrl.value = origin;
    say(t("options_saved"), false);
  });
};

test.onclick = async () => {
  say(t("options_testing"), false);
  const time = new Date().toLocaleTimeString(chrome.i18n.getUILanguage());
  const response = (await chrome.runtime.sendMessage({
    type: "check",
    requestId: `options-${Date.now()}`,
    paragraphs: [t("options_test_text", time)],
  })) as CheckResponse;
  if (response.ok) say(t("options_test_ok"), false);
  else say(describe({ error: response.error, resetsAt: response.resetsAt }), true);
};

interface HelperReply {
  ok: boolean;
  status?: HelperStatus;
  error?: CheckError;
}

function describeHelper(reply: HelperReply): { text: string; error: boolean } {
  if (!reply.ok || !reply.status) return { text: describe({ error: reply.error ?? "helper_crashed" }), error: true };
  const status = reply.status;
  if (status.problem === "not_configured") return { text: describe({ error: "helper_unconfigured" }), error: true };
  if (!status.login) return { text: t("options_helper_no_claude", status.version, status.claude ?? "?"), error: true };
  if (!status.login.loggedIn) return { text: describe({ error: "not_logged_in" }), error: true };
  if (status.login.authMethod !== "claude.ai") return { text: describe({ error: "no_subscription" }), error: true };
  const plan = status.login.subscriptionType ? ` (${status.login.subscriptionType})` : "";
  return { text: t("options_helper_ready", status.version, plan), error: false };
}

async function showHelper(): Promise<void> {
  helperStatus.textContent = t("options_checking_helper");
  helperStatus.classList.remove("error");
  const reply = (await chrome.runtime.sendMessage({ type: "helper-status" })) as HelperReply;
  const shown = describeHelper(reply);
  helperStatus.textContent = shown.text;
  helperStatus.classList.toggle("error", shown.error);
}

function showConnection(connection: Connection): void {
  for (const radio of radios) radio.checked = radio.value === connection;
  localPanel.hidden = connection !== "local";
  serverPanel.hidden = connection !== "server";
  if (connection === "local") void showHelper();
}

for (const radio of radios) {
  radio.onchange = async () => {
    const connection = radio.value as Connection;
    await saveSettings({ connection });
    showConnection(connection);
  };
}
recheck.onclick = () => void showHelper();

localizePage();
void loadSettings().then((settings) => {
  serverUrl.value = settings.serverUrl;
  accessKey.value = settings.accessKey;
  showConnection(connectionOf(settings));
});
void showSites();
