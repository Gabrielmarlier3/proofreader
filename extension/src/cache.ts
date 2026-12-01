import type { Issue } from "./shared/types";

export interface Area {
  get(key: string): Promise<Record<string, unknown>>;
  set(items: Record<string, unknown>): Promise<void>;
}

// The issues of each checked sentence, oldest dropped first, kept in a storage area that outlives the service worker.
export class Checks {
  private readonly entries = new Map<string, Issue[]>();
  private readonly loaded: Promise<void>;
  private timer: ReturnType<typeof setTimeout> | undefined;

  constructor(private readonly area: Area, private readonly limit = 2000, private readonly delay = 500, private readonly key = "checks") {
    this.loaded = area.get(key).then(
      (stored) => {
        const saved = stored[key];
        if (!Array.isArray(saved)) return;
        for (const entry of saved) {
          if (Array.isArray(entry) && typeof entry[0] === "string" && Array.isArray(entry[1]) && !this.entries.has(entry[0])) this.entries.set(entry[0], entry[1] as Issue[]);
        }
        this.trim();
      },
      () => undefined,
    );
  }

  ready(): Promise<void> {
    return this.loaded;
  }

  has(key: string): boolean {
    return this.entries.has(key);
  }

  get(key: string): Issue[] | undefined {
    return this.entries.get(key);
  }

  delete(key: string): void {
    if (this.entries.delete(key)) this.save();
  }

  set(key: string, issues: Issue[]): void {
    this.entries.delete(key);
    this.entries.set(key, issues);
    this.trim();
    this.save();
  }

  private trim(): void {
    while (this.entries.size > this.limit) {
      const oldest = this.entries.keys().next().value;
      if (oldest === undefined) break;
      this.entries.delete(oldest);
    }
  }

  private save(): void {
    if (this.timer !== undefined) return;
    this.timer = setTimeout(() => {
      this.timer = undefined;
      void this.area.set({ [this.key]: [...this.entries] }).catch(() => undefined);
    }, this.delay);
  }
}
