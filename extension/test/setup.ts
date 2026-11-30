import messages from "../static/_locales/pt_BR/messages.json";

const table = messages as Record<string, { message: string }>;

(globalThis as unknown as { chrome: unknown }).chrome = {
  i18n: {
    getUILanguage: () => "pt-BR",
    getMessage: (key: string, values: string[] = []) =>
      (table[key]?.message ?? "").replace(/\$(\d)/g, (_, n: string) => values[Number(n) - 1] ?? ""),
  },
};
