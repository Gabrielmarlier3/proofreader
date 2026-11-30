import { t } from "../shared/i18n";
import type { CheckError, Kind } from "../shared/types";
import { around, wordOf, type Located } from "./paragraphs";

export type Filter = "all" | Kind;

export const kinds: Kind[] = ["spelling", "grammar", "punctuation"];

export interface Progress {
  checked: number;
  total: number;
  checking: boolean;
}

export interface Chip {
  filter: Filter;
  label: string;
  count: number;
  pressed: boolean;
}

export interface Row {
  issue: Located;
  before: string;
  after: string;
  word: string | null;
}

export type ListView =
  | { kind: "list"; title: string; progress: string | null; ratio: number; chips: Chip[]; rows: Row[]; filter: Filter; applyLabel: string }
  | { kind: "empty"; title: string; text: string }
  | { kind: "error"; title: string; text: string };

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
  not_configured: "setup",
  check_failed: "other",
  aborted: "other",
};

// Picks the singular or the plural text of a count.
export function counted(n: number, one: string, many: string): string {
  return n === 1 ? t(one, "1") : t(many, String(n));
}

// What the list of a field shows: its issues by kind, the progress of a long text, or why there is nothing to show.
export function listView(issues: Located[], wanted: Filter, progress: Progress, error: { error: CheckError; message: string } | null): ListView {
  const loading = progress.checking && progress.checked < progress.total;
  if (issues.length === 0 && error) return { kind: "error", title: t(`error_title_${errorTitles[error.error]}`), text: error.message };
  if (issues.length === 0 && !loading) {
    const text = progress.total === 0 ? t("empty_text_none") : counted(progress.total, "empty_text_one", "empty_text_many");
    return { kind: "empty", title: t("empty_title"), text };
  }
  const present = kinds.filter((k) => issues.some((i) => i.kind === k));
  const filter: Filter = wanted !== "all" && present.includes(wanted) ? wanted : "all";
  const shown = filter === "all" ? issues : issues.filter((i) => i.kind === filter);
  const chips: Chip[] = [
    { filter: "all", label: t("filter_all"), count: issues.length, pressed: filter === "all" },
    ...present.map((k) => ({ filter: k, label: t(`kind_${k}`), count: issues.filter((i) => i.kind === k).length, pressed: filter === k })),
  ];
  let applyLabel = t("list_apply_all");
  if (filter !== "all") applyLabel = t(`list_apply_${filter}`, String(shown.length));
  else if (loading) applyLabel = counted(shown.length, "list_apply_found_one", "list_apply_found_many");
  return {
    kind: "list",
    title: issues.length === 0 ? t("badge_checking") : counted(issues.length, loading ? "list_so_far_one" : "list_title_one", loading ? "list_so_far_many" : "list_title_many"),
    progress: loading ? t("list_progress", String(progress.checked), String(progress.total)) : null,
    ratio: progress.total === 0 ? 0 : progress.checked / progress.total,
    chips,
    rows: shown.map((issue) => ({ issue, ...around(issue.line, issue.start, issue.end), word: wordOf(issue) })),
    filter,
    applyLabel,
  };
}
