// Returns the text of key in the browser's language, with $1, $2… replaced by values.
export function t(key: string, ...values: string[]): string {
  return chrome.i18n.getMessage(key, values) || key;
}

// Fills every element marked with data-i18n, and the placeholders and labels marked with data-i18n-placeholder and data-i18n-label.
export function localizePage(root: ParentNode = document): void {
  root.querySelectorAll<HTMLElement>("[data-i18n]").forEach((el) => {
    el.textContent = t(el.dataset.i18n ?? "");
  });
  root.querySelectorAll<HTMLInputElement>("[data-i18n-placeholder]").forEach((el) => {
    el.placeholder = t(el.dataset.i18nPlaceholder ?? "");
  });
  root.querySelectorAll<HTMLElement>("[data-i18n-label]").forEach((el) => {
    el.setAttribute("aria-label", t(el.dataset.i18nLabel ?? ""));
  });
  document.documentElement.lang = chrome.i18n.getUILanguage();
}

// Picks the singular or the plural text of a count.
export function counted(n: number, one: string, many: string): string {
  return n === 1 ? t(one, "1") : t(many, String(n));
}
