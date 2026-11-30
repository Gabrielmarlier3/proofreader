import type { CheckError, Status } from "./types";

export interface Settings {
  enabled: boolean;
  disabledSites: string[];
  serverUrl: string;
  accessKey: string;
}

export const defaults: Settings = { enabled: true, disabledSites: [], serverUrl: "", accessKey: "" };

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

const messages: Record<CheckError, string> = {
  not_configured: "Falta configurar o endereço do servidor e a chave de acesso.",
  offline: "O servidor está fora de alcance. O Tailscale está ligado?",
  unauthorized: "O servidor recusou a chave de acesso.",
  rate_limited: "O limite de correções por hora foi atingido.",
  subscription_limit: "O limite da assinatura do Claude foi atingido.",
  billing_guard: "O servidor parou de corrigir porque o uso saiu da assinatura. Veja os logs do servidor.",
  check_failed: "O servidor não conseguiu corrigir agora.",
  aborted: "A correção foi cancelada.",
};

// Describes the last check in Portuguese for the popup, the options page and the field badge.
export function describe(status: Pick<Status, "error" | "resetsAt"> | null): string {
  if (!status) return "Nenhuma correção feita ainda.";
  if (!status.error) return "Conectado ao servidor.";
  const text = messages[status.error];
  if (status.error === "subscription_limit" && status.resetsAt) {
    const at = new Date(status.resetsAt);
    if (!Number.isNaN(at.getTime())) {
      return `${text} Volta às ${at.toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" })}.`;
    }
  }
  return text;
}
