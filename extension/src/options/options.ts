import { button, element, icon, icons } from "../shared/dom";
import { releasePage, sourcePage } from "../shared/helper";
import { counted, localizePage, t } from "../shared/i18n";
import { loadSettings, saveSettings } from "../shared/settings";

const keys = document.getElementById("keys") as HTMLElement;
const changeShortcut = document.getElementById("change-shortcut") as HTMLButtonElement;
const words = document.getElementById("words") as HTMLUListElement;
const wordCount = document.getElementById("word-count") as HTMLElement;
const noWords = document.getElementById("no-words") as HTMLElement;
const sites = document.getElementById("sites") as HTMLUListElement;
const siteCount = document.getElementById("site-count") as HTMLElement;
const noSites = document.getElementById("no-sites") as HTMLElement;

async function showShortcut(): Promise<void> {
  const commands = await chrome.commands.getAll();
  const shortcut = commands.find((c) => c.name === "open-list")?.shortcut ?? "";
  if (!shortcut) {
    keys.textContent = t("advanced_no_shortcut");
    return;
  }
  const parts: (HTMLElement | string)[] = [];
  shortcut.split("+").forEach((key, i) => {
    if (i > 0) parts.push(element("span", "", "+"));
    parts.push(element("kbd", "", key));
  });
  keys.replaceChildren(...parts);
}

function initial(host: string): string {
  return host.replace(/^(www|web|app|docs|mail)\./, "").charAt(0);
}

// Lists the dictionary and the sites turned off, each with a button that undoes it.
async function showLists(): Promise<void> {
  const settings = await loadSettings();
  wordCount.textContent = counted(settings.dictionary.length, "word_count_one", "word_count_many");
  noWords.hidden = settings.dictionary.length > 0;
  words.hidden = settings.dictionary.length === 0;
  words.replaceChildren(
    ...settings.dictionary.map((word) => {
      const item = element("li");
      const remove = button("", undefined, t("advanced_remove_word", word));
      remove.setAttribute("aria-label", remove.title);
      remove.append(icon(icons.close, 13, 2.4));
      remove.addEventListener("click", async () => {
        const current = (await loadSettings()).dictionary;
        await saveSettings({ dictionary: current.filter((w) => w !== word) });
      });
      item.append(element("span", "", word), remove);
      return item;
    }),
  );
  siteCount.textContent = counted(settings.disabledSites.length, "site_count_one", "site_count_many");
  noSites.hidden = settings.disabledSites.length > 0;
  sites.hidden = settings.disabledSites.length === 0;
  sites.replaceChildren(
    ...settings.disabledSites.map((host) => {
      const item = element("li");
      const badge = element("span", "initial", initial(host));
      badge.setAttribute("aria-hidden", "true");
      const turnOn = button("btn quiet", t("advanced_turn_on"));
      turnOn.addEventListener("click", async () => {
        const current = (await loadSettings()).disabledSites;
        await saveSettings({ disabledSites: current.filter((h) => h !== host) });
      });
      item.append(badge, element("span", "host", host), turnOn);
      return item;
    }),
  );
}

changeShortcut.addEventListener("click", () => void chrome.tabs.create({ url: "chrome://extensions/shortcuts" }));

chrome.storage.onChanged.addListener((changes, area) => {
  if (area === "local" && (changes.dictionary || changes.disabledSites)) void showLists();
});

localizePage();
const version = chrome.runtime.getManifest().version;
(document.getElementById("version") as HTMLElement).textContent = version;
(document.getElementById("about") as HTMLElement).textContent = t("advanced_version", version);
(document.getElementById("source") as HTMLAnchorElement).href = sourcePage;
(document.getElementById("installers") as HTMLAnchorElement).href = releasePage;
void showShortcut();
void showLists();
