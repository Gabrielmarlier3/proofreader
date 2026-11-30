import { describe, loadSettings, saveSettings } from "../shared/settings";
import type { CheckResponse } from "../shared/types";

const form = document.getElementById("server") as HTMLFormElement;
const serverUrl = document.getElementById("server-url") as HTMLInputElement;
const accessKey = document.getElementById("access-key") as HTMLInputElement;
const test = document.getElementById("test") as HTMLButtonElement;
const serverStatus = document.getElementById("server-status") as HTMLElement;
const sites = document.getElementById("sites") as HTMLUListElement;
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
      remove.textContent = "Ligar de novo";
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
    say("Use um endereço que comece com https://.", true);
    return;
  }
  void chrome.permissions.request({ origins: [`${origin}/*`] }).then(async (granted) => {
    if (!granted) {
      say("Sem a permissão para esse endereço a extensão não consegue falar com o servidor.", true);
      return;
    }
    await saveSettings({ serverUrl: origin, accessKey: accessKey.value.trim() });
    serverUrl.value = origin;
    say("Salvo.", false);
  });
};

test.onclick = async () => {
  say("Testando…", false);
  const time = new Date().toLocaleTimeString("pt-BR");
  const response = (await chrome.runtime.sendMessage({
    type: "check",
    requestId: `options-${Date.now()}`,
    paragraphs: [`Teste de conexão feito às ${time}.`],
  })) as CheckResponse;
  if (response.ok) say("Conectado: o servidor corrigiu um texto de teste.", false);
  else say(describe({ error: response.error, resetsAt: response.resetsAt }), true);
};

void loadSettings().then((settings) => {
  serverUrl.value = settings.serverUrl;
  accessKey.value = settings.accessKey;
});
void showSites();
