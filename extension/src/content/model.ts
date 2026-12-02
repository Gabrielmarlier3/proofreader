import type { CheckError } from "../shared/types";
import type { Located } from "./paragraphs";
import type { Box } from "./rects";
import type { Progress } from "./view";

export interface Mark {
  issue: Located;
  boxes: Box[];
}

export type BadgeState = { kind: "hidden" } | { kind: "count"; count: number } | { kind: "checking" } | { kind: "error"; message: string } | { kind: "clean" };

export interface Snapshot {
  marks: Mark[];
  fixes: Mark[];
  field: Box | null;
  badge: BadgeState;
  progress: Progress;
  error: { error: CheckError; message: string } | null;
}

export type Undo = () => void;

export interface Actions {
  apply(issues: Located[]): Promise<Undo | null>;
  ignore(issues: Located[]): Undo;
  ignoreAlways(issue: Located): Promise<Undo | null>;
  turnOffSite(): void;
  openSettings(): void;
  retry(): void;
  undoFix(mark: Located): Promise<void>;
  keepFix(mark: Located): void;
}
