import { button, element, icon, icons } from "../shared/dom";
import { backendNames, chosen, downloads, experimental, localOf, signInCommands, summary, type HelperReply, type Local } from "../shared/helper";
import { localizePage, t } from "../shared/i18n";
import { connectionOf, describe, loadSettings, saveSettings, type Settings } from "../shared/settings";
import type { BackendState, CheckResponse, Connection, Status } from "../shared/types";

const enabledSwitch = document.getElementById("enabled") as HTMLButtonElement;
const siteRow = document.getElementById("site-row") as HTMLElement;
const siteName = document.getElementById("site-name") as HTMLElement;
const siteSwitch = document.getElementById("site") as HTMLButtonElement;
const autoFixSwitch = document.getElementById("auto-fix") as HTMLButtonElement;
const autoFixRow = document.getElementById("auto-fix-row") as HTMLElement;
const reload = document.getElementById("reload") as HTMLElement;
const reloadTab = document.getElementById("reload-tab") as HTMLButtonElement;
const segments = Array.from(document.querySelectorAll<HTMLButtonElement>("[data-connection]"));
const localCard = document.getElementById("local-card") as HTMLElement;
const form = document.getElementById("server-form") as HTMLFormElement;
const serverUrl = document.getElementById("server-url") as HTMLInputElement;
const accessKey = document.getElementById("access-key") as HTMLInputElement;
const showKey = document.getElementById("show-key") as HTMLButtonElement;
const test = document.getElementById("test") as HTMLButtonElement;
const result = document.getElementById("server-result") as HTMLElement;
const status = document.getElementById("status") as HTMLElement;
const statusDot = document.getElementById("status-dot") as HTMLElement;
const statusText = document.getElementById("status-text") as HTMLElement;
const advanced = document.getElementById("advanced") as HTMLAnchorElement;

let settings: Settings;
let host = "";
let tabId: number | undefined;
let local: Local | null = null;
let lastReply: HelperReply | null = null;
let choices: BackendState[] = [];
let last: Status | null = null;
let platform: chrome.runtime.PlatformInfo | null = null;

function hostOf(url: string | undefined): string {
  try {
    const parsed = new URL(url ?? "");
    return parsed.protocol === "http:" || parsed.protocol === "https:" ? parsed.hostname : "";
  } catch {
    return "";
  }
}

function originOf(value: string): string | null {
  try {
    const url = new URL(value.trim());
    return url.protocol === "https:" ? url.origin : null;
  } catch {
    return null;
  }
}

function siteOff(): boolean {
  return host !== "" && settings.disabledSites.includes(host);
}

function showSwitches(): void {
  enabledSwitch.setAttribute("aria-checked", String(settings.enabled));
  siteRow.hidden = host === "";
  siteName.textContent = host;
  siteSwitch.setAttribute("aria-checked", String(settings.enabled && !siteOff()));
  siteSwitch.disabled = !settings.enabled;
  siteRow.classList.toggle("off", !settings.enabled);
  autoFixSwitch.setAttribute("aria-checked", String(settings.autoFix));
  autoFixSwitch.disabled = !settings.enabled;
  autoFixRow.classList.toggle("off", !settings.enabled);
}

function showFooter(): void {
  const line = summary({
    enabled: settings.enabled,
    siteOff: siteOff(),
    connection: connectionOf(settings),
    local,
    serverSaved: Boolean(settings.serverUrl && settings.accessKey),
    last,
  });
  statusText.textContent = line.text;
  statusDot.className = `dot ${line.tone}`;
  status.classList.toggle("bad", line.tone === "bad" && last?.error === "subscription_limit");
}

function say(kind: "hint" | "ok" | "bad", text: string, action?: HTMLButtonElement): void {
  result.className = `result ${kind}`;
  const parts: (Node | string)[] = [];
  if (kind === "ok") parts.push(icon(icons.check, 15, 2.4));
  if (kind === "bad") parts.push(icon(icons.notice, 15, 2.2));
  const words = element("span", "", text);
  if (action) words.append(" ", action);
  parts.push(words);
  result.replaceChildren(...parts);
}

function card(tone: "good" | "bad" | "wait", glyph: string[], title: string, detail: string, ...extra: HTMLElement[]): HTMLElement[] {
  const row = element("div", "row");
  const circle = element("span", `icon-circle ${tone}`);
  circle.setAttribute("aria-hidden", "true");
  circle.append(icon(glyph, 17, 2.3));
  const words = element("div");
  words.append(element("strong", "", title));
  if (detail) words.append(element("span", "detail", detail));
  row.append(circle, words);
  return [row, ...extra];
}

function verifyButton(label: string, className = "btn link"): HTMLButtonElement {
  const el = button(className, t(label));
  el.addEventListener("click", () => void verify());
  return el;
}

function downloadButtons(): HTMLElement {
  const links = downloads(platform);
  const row = element("div", "buttons");
  const windows = element("a", links.primary === "windows" ? "btn primary" : "btn", t("popup_download_windows"));
  windows.href = links.windows;
  const linux = element("a", links.primary === "linux" ? "btn primary" : "btn", t("popup_download_linux"));
  linux.href = links.linux;
  for (const link of [windows, linux]) link.target = "_blank";
  row.append(...(links.primary === "linux" ? [linux, windows] : [windows, linux]), verifyButton("popup_verify"));
  return row;
}

function steps(): HTMLElement {
  const list = element("ol", "steps");
  const open = element("li");
  if (platform?.os === "linux") open.append(`${t("popup_step_linux")} `, element("code", "", "./proofreader install"));
  else open.textContent = t("popup_step_windows");
  list.append(element("li", "", t("popup_step_download")), open, element("li", "", t("popup_step_verify")));
  return list;
}

function nameOf(backend: string): string {
  return backendNames[backend] ?? backend;
}

function signIn(title: string, detail: string, backend: string): HTMLElement[] {
  const command = element("div", "command");
  command.append(element("span", "muted", "$"));
  (signInCommands[backend] ?? ["claude", "/login"]).forEach((part, i) => {
    if (i > 0) command.append(element("span", "muted", t("popup_then")));
    command.append(element("code", "", part));
  });
  const again = element("div");
  again.append(verifyButton("popup_verify_again", "btn"));
  return card("bad", icons.person, title, detail, command, again);
}

// The list of the AIs the helper found, shown when there is more than one; picking one saves it and shows its state.
function picker(current: string): HTMLElement {
  const row = element("label", "ai-row");
  row.append(element("span", "ai-label", t("popup_ai")));
  const select = element("select", "ai-select");
  for (const choice of choices) {
    const label = nameOf(choice.name) + (experimental.has(choice.name) ? ` (${t("popup_experimental")})` : "");
    const option = element("option", "", label);
    option.value = choice.name;
    option.selected = choice.name === current;
    select.append(option);
  }
  select.addEventListener("change", () => {
    settings.backend = select.value;
    void saveSettings({ backend: select.value });
    local = localOf(lastReply ?? { ok: false, error: "helper_crashed" }, select.value);
    showLocal();
    showFooter();
  });
  row.append(select);
  return row;
}

function showLocal(): void {
  const state = local ?? { kind: "checking" };
  let parts: HTMLElement[];
  if (platform?.os === "mac" && state.kind === "missing") parts = card("bad", icons.notice, t("popup_missing_title"), t("popup_mac"));
  else if (state.kind === "checking") parts = card("wait", icons.wait, t("popup_checking_helper"), "");
  else if (state.kind === "ready") {
    const plan = state.plan ? state.plan.charAt(0).toUpperCase() + state.plan.slice(1) : "";
    const detail = plan ? t("popup_ready_plan", state.version, nameOf(state.backend), plan) : t("popup_ready_any", state.version, nameOf(state.backend));
    parts = card("good", icons.check, t("popup_ready"), detail);
    parts[0]!.append(verifyButton("popup_verify"));
  } else if (state.kind === "missing") parts = card("bad", icons.download, t("popup_missing_title"), t("popup_missing_detail"), steps(), downloadButtons());
  else if (state.kind === "reinstall") parts = card("bad", icons.download, t("popup_reinstall_title"), state.message, downloadButtons());
  else if (state.kind === "signed_out") parts = signIn(t("popup_signed_out_title", nameOf(state.backend)), t("popup_signed_out_detail"), state.backend);
  else if (state.kind === "api_key") parts = signIn(t("popup_api_key_title", nameOf(state.backend)), t("popup_api_key_detail"), state.backend);
  else {
    const again = element("div");
    again.append(verifyButton("popup_verify_again", "btn"));
    parts = card("bad", icons.notice, t("error_title_helper"), state.message, again);
  }
  if (choices.length > 1 && state.kind !== "checking") {
    const current = "backend" in state ? state.backend : chosen(choices, settings.backend)?.name ?? "";
    parts.unshift(picker(current));
  }
  localCard.replaceChildren(...parts);
}

async function verify(): Promise<void> {
  local = { kind: "checking" };
  showLocal();
  showFooter();
  const reply = (await chrome.runtime.sendMessage({ type: "helper-status" }).catch(() => null)) as HelperReply | null;
  lastReply = reply;
  choices = reply?.status?.backends ?? [];
  local = localOf(reply ?? { ok: false, error: "helper_crashed" }, settings.backend);
  showLocal();
  showFooter();
}

async function checkPermission(): Promise<void> {
  if (!settings.serverUrl) {
    say("hint", t("popup_save_hint"));
    return;
  }
  const origins = [`${settings.serverUrl}/*`];
  if (await chrome.permissions.contains({ origins })) {
    say("hint", t("popup_save_hint"));
    return;
  }
  const grant = button("btn link", t("popup_grant"));
  grant.addEventListener("click", () => {
    void chrome.permissions.request({ origins }).then((granted) => say(granted ? "ok" : "bad", t(granted ? "popup_saved" : "popup_permission")));
  });
  say("bad", t("popup_needs_permission"), grant);
}

function showConnection(): void {
  const connection = connectionOf(settings);
  for (const segment of segments) segment.setAttribute("aria-checked", String(segment.dataset.connection === connection));
  localCard.hidden = connection !== "local";
  form.hidden = connection !== "server";
  if (connection === "local" && local === null) void verify();
  if (connection === "server") void checkPermission();
  showFooter();
}

// Saves the address and key, asking for access to the address in the same click so the browser shows its prompt.
async function save(): Promise<boolean> {
  const origin = originOf(serverUrl.value);
  if (!origin) {
    say("bad", t("popup_https"));
    return false;
  }
  const key = accessKey.value.trim();
  if (!key) {
    say("bad", t("popup_key_missing"));
    return false;
  }
  const asked = chrome.permissions.request({ origins: [`${origin}/*`] });
  settings = { ...settings, connection: "server", serverUrl: origin, accessKey: key };
  await saveSettings({ connection: "server", serverUrl: origin, accessKey: key });
  serverUrl.value = origin;
  showFooter();
  const granted = await asked.catch(() => false);
  if (!granted) say("bad", t("popup_permission"));
  return granted;
}

async function showReload(): Promise<void> {
  if (!host || tabId === undefined || !settings.enabled || siteOff()) {
    reload.hidden = true;
    return;
  }
  reload.hidden = await chrome.tabs.sendMessage(tabId, { type: "ping" }).then(() => true, () => false);
}

enabledSwitch.addEventListener("click", () => {
  settings.enabled = !settings.enabled;
  void saveSettings({ enabled: settings.enabled });
  showSwitches();
  showFooter();
  void showReload();
});

siteSwitch.addEventListener("click", () => {
  const others = settings.disabledSites.filter((h) => h !== host);
  settings.disabledSites = siteOff() ? others : [...others, host];
  void saveSettings({ disabledSites: settings.disabledSites });
  showSwitches();
  showFooter();
  void showReload();
});

autoFixSwitch.addEventListener("click", () => {
  settings.autoFix = !settings.autoFix;
  void saveSettings({ autoFix: settings.autoFix });
  showSwitches();
});

reloadTab.addEventListener("click", () => {
  if (tabId !== undefined) void chrome.tabs.reload(tabId).then(() => window.close());
});

for (const segment of segments) {
  segment.addEventListener("click", () => {
    const connection = segment.dataset.connection as Connection;
    settings.connection = connection;
    void saveSettings({ connection });
    showConnection();
  });
}

showKey.addEventListener("click", () => {
  const shown = accessKey.type === "text";
  accessKey.type = shown ? "password" : "text";
  showKey.setAttribute("aria-label", t(shown ? "popup_show_key" : "popup_hide_key"));
});

form.addEventListener("submit", (event) => {
  event.preventDefault();
  void save().then((granted) => {
    if (granted) say("ok", t("popup_saved"));
  });
});

test.addEventListener("click", () => {
  void save().then(async (granted) => {
    if (!granted) return;
    say("hint", t("popup_testing"));
    const time = new Date().toLocaleTimeString(chrome.i18n.getUILanguage());
    const response = (await chrome.runtime.sendMessage({ type: "check", requestId: `popup-${Date.now()}`, paragraphs: [t("popup_test_text", time)] })) as CheckResponse;
    if (response.ok) say("ok", t("popup_test_ok"));
    else say("bad", describe({ error: response.error, resetsAt: response.resetsAt }));
    last = (((await chrome.storage.session.get("status")) as { status?: Status }).status) ?? null;
    showFooter();
  });
});

advanced.addEventListener("click", (event) => {
  event.preventDefault();
  void chrome.runtime.openOptionsPage().then(() => window.close());
});

async function start(): Promise<void> {
  localizePage();
  showKey.setAttribute("aria-label", t("popup_show_key"));
  settings = await loadSettings();
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  host = hostOf(tab?.url);
  tabId = tab?.id;
  platform = await chrome.runtime.getPlatformInfo().catch(() => null);
  last = (((await chrome.storage.session.get("status")) as { status?: Status }).status) ?? null;
  serverUrl.value = settings.serverUrl;
  accessKey.value = settings.accessKey;
  showSwitches();
  showConnection();
  void showReload();
}

void start();
