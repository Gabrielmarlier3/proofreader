export const overlayCss = `
:host { all: initial; }
.layer {
  --surface: #ffffff; --text: #1b1f24; --muted: #5f6670; --line: #e3e5e9; --soft: #eef0f3; --selected: #eef4fd;
  --accent: #0b63c4; --accent-hover: #0a58ad; --apply-bg: #e7f0fb; --apply-fg: #0a58ad; --link: #0a58ad;
  --del: #b3261e; --ins: #13703f; --chip-on-bg: #eef4fd; --chip-on-border: #9fc2ee;
  --spelling: #d4373d; --grammar: #c47a06; --punctuation: #0e8276; --mark: rgba(212, 55, 61, 0.16); --fixed-mark: rgba(19, 112, 63, 0.14);
  --ok-bg: #e6f4ec; --ok: #13703f; --warn-bg: #fdf0e1; --warn: #a55a00;
  --toast-bg: #1b1f24; --toast-fg: #ffffff; --toast-action: #8cc4ff; --kbd: #f4f5f7;
  --shadow: 0 16px 40px rgba(16, 24, 40, 0.16), 0 2px 6px rgba(16, 24, 40, 0.08);
  --font: Inter, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  position: fixed; inset: 0; pointer-events: none; z-index: 2147483646;
}
@media (prefers-color-scheme: dark) {
  .layer {
    --surface: #1a1c1f; --text: #eceef1; --muted: #a3a9b2; --line: #30343a; --soft: #25282d; --selected: #1c2a3d;
    --accent: #1f6fcc; --accent-hover: #2b7ad6; --apply-bg: #1d2b3d; --apply-fg: #8cc4ff; --link: #8cc4ff;
    --del: #ff8f86; --ins: #6fd69a; --chip-on-bg: #1c2a3d; --chip-on-border: #3b6aa3;
    --spelling: #ff6b6b; --grammar: #f2b240; --punctuation: #3cc4b4; --mark: rgba(255, 107, 107, 0.2); --fixed-mark: rgba(111, 214, 154, 0.18);
    --ok-bg: #173326; --ok: #6fd69a; --warn-bg: #3a2a14; --warn: #f2b240;
    --toast-bg: #eceef1; --toast-fg: #1a1c1f; --toast-action: #0b63c4; --kbd: #25282d;
    --shadow: 0 16px 40px rgba(0, 0, 0, 0.5), 0 2px 6px rgba(0, 0, 0, 0.3);
  }
}
button { font: inherit; }
button:focus-visible { outline: 2px solid var(--accent); outline-offset: 1px; }
svg { flex: none; }
.scratch { position: fixed; left: 0; top: 0; width: 0; height: 0; overflow: visible; visibility: hidden; }
.line { position: fixed; height: 2px; border-radius: 1px; pointer-events: none; }
.line.spelling, .dot.spelling { background: var(--spelling); }
.line.grammar, .dot.grammar { background: var(--grammar); }
.line.punctuation, .dot.punctuation { background: var(--punctuation); }
.line.fixed { height: 2px; background: repeating-linear-gradient(90deg, var(--ok) 0 4px, transparent 4px 7px); }
.dot.fixed { background: var(--ok); }
.mark.fixed { background: var(--fixed-mark); }
.card .arrow { color: var(--muted); }
.mark { position: fixed; pointer-events: none; border-radius: 2px; background: var(--mark); }
.badge {
  position: fixed; pointer-events: auto; box-sizing: border-box; min-width: 20px; height: 20px; padding: 0 6px;
  border: none; border-radius: 10px; color: #fff; background: #e5484d; cursor: pointer;
  font: 600 11px/20px var(--font); text-align: center; box-shadow: 0 1px 3px rgba(0, 0, 0, 0.3);
}
.badge.checking { background: #8b8d98; }
.badge.clean { background: #30a46c; animation: badge-fade 0.3s ease-in 1.2s forwards; }
.badge.clean svg { display: block; margin: 4px auto 0; }
@keyframes badge-fade { to { opacity: 0; } }
.wave { display: inline-flex; align-items: center; gap: 2px; height: 20px; vertical-align: top; }
.wave i { width: 3px; height: 3px; border-radius: 50%; background: #fff; animation: wave 0.9s ease-in-out infinite; }
.wave i:nth-child(2) { animation-delay: 0.15s; }
.wave i:nth-child(3) { animation-delay: 0.3s; }
@keyframes wave { 0%, 50%, 100% { transform: translateY(0); } 25% { transform: translateY(-3px); } }
@media (prefers-reduced-motion: reduce) { .wave i { animation: none; } }
.badge.error { background: #60646c; }
.card, .panel {
  position: fixed; pointer-events: auto; box-sizing: border-box; background: var(--surface); color: var(--text);
  border: 1px solid var(--line); box-shadow: var(--shadow); font: 13px/1.45 var(--font);
}
.card { width: max-content; max-width: 320px; padding: 12px 14px; border-radius: 10px; display: flex; flex-direction: column; gap: 8px; }
.card .fix { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 8px; font-size: 13.5px; }
.card .apply {
  padding: 4px 10px; border: none; border-radius: 6px; color: #fff; background: var(--accent); cursor: pointer;
  font-weight: 600; overflow-wrap: anywhere; text-align: left;
}
.card .apply:hover { background: var(--accent-hover); }
.card .reason { margin: 0; color: var(--muted); font-size: 12.5px; }
.card .actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 4px; }
.quiet {
  display: inline-flex; align-items: center; gap: 6px; height: 28px; padding: 0 8px; border: none; border-radius: 6px;
  background: transparent; color: var(--muted); cursor: pointer; font-size: 12.5px; font-weight: 500;
}
.quiet:hover { background: var(--soft); color: var(--text); }
.quiet.link { color: var(--link); font-weight: 600; }
del { color: var(--del); text-decoration-thickness: 1.5px; overflow-wrap: anywhere; }
ins { color: var(--ins); text-decoration: none; font-weight: 600; overflow-wrap: anywhere; }
.dot { display: inline-block; width: 7px; height: 7px; border-radius: 50%; flex: none; }
.tag {
  display: inline-flex; align-items: center; gap: 6px; align-self: flex-start; height: 22px; padding: 0 8px; border-radius: 11px;
  background: var(--soft); color: var(--muted); font-size: 11.5px; font-weight: 600; letter-spacing: 0.02em;
}
.tag .dot { width: 6px; height: 6px; }
.panel {
  width: 380px; max-width: calc(100vw - 12px); max-height: min(600px, calc(100vh - 12px)); border-radius: 12px;
  display: flex; flex-direction: column; overflow: hidden;
}
.head { display: flex; flex-direction: column; gap: 10px; padding: 14px 14px 12px 16px; border-bottom: 1px solid var(--line); }
.title-row { display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; }
.title-row > div { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.title { margin: 0; font-size: 15px; font-weight: 650; letter-spacing: -0.01em; }
.sub { margin: 0; font-size: 12px; color: var(--muted); }
.close {
  flex: none; width: 28px; height: 28px; display: inline-flex; align-items: center; justify-content: center; margin: -4px -4px 0 0;
  padding: 0; border: none; border-radius: 6px; background: transparent; color: var(--muted); cursor: pointer;
}
.close:hover { background: var(--soft); color: var(--text); }
.bar { height: 3px; border-radius: 2px; background: var(--soft); overflow: hidden; }
.bar > div { height: 3px; border-radius: 2px; background: var(--accent); transition: width 0.3s; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; }
.chip {
  display: inline-flex; align-items: center; gap: 6px; height: 26px; padding: 0 10px; border: 1px solid var(--line); border-radius: 13px;
  background: transparent; color: var(--text); font-size: 12px; font-weight: 500; cursor: pointer;
}
.chip[aria-pressed="true"] { background: var(--chip-on-bg); border-color: var(--chip-on-border); }
.chip .n { color: var(--muted); font-variant-numeric: tabular-nums; }
.bulk { display: flex; gap: 8px; }
.all {
  flex: 1; height: 36px; display: inline-flex; align-items: center; justify-content: center; gap: 8px; border: none; border-radius: 8px;
  background: var(--accent); color: #fff; font-size: 13px; font-weight: 600; cursor: pointer;
}
.all:hover { background: var(--accent-hover); }
.none {
  height: 36px; padding: 0 12px; border: 1px solid var(--line); border-radius: 8px; background: transparent; color: var(--text);
  font-size: 13px; font-weight: 500; cursor: pointer;
}
.none:hover { background: var(--soft); }
.rows { list-style: none; margin: 0; padding: 0; flex: 1; min-height: 0; overflow-y: auto; overscroll-behavior: contain; }
.rows.with-toast { padding-bottom: 64px; }
.row { display: flex; flex-direction: column; gap: 8px; padding: 10px 10px 10px 14px; border-bottom: 1px solid var(--soft); }
.row[aria-selected="true"] { background: var(--selected); }
.top { display: flex; align-items: flex-start; gap: 8px; }
.text {
  flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 2px; padding: 2px 0 0; border: none; border-radius: 4px;
  background: transparent; color: inherit; text-align: left; cursor: pointer;
}
.sentence { display: block; font-size: 13.5px; line-height: 1.45; overflow-wrap: anywhere; }
.sentence .dot { margin-right: 7px; vertical-align: 2px; }
.ctx { color: var(--muted); white-space: pre-wrap; }
.why { display: block; font-size: 12px; color: var(--muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.row[aria-selected="true"] .why { white-space: normal; }
.acts { flex: none; display: flex; gap: 4px; }
.ok, .no { width: 34px; height: 34px; display: inline-flex; align-items: center; justify-content: center; padding: 0; border-radius: 8px; cursor: pointer; }
.ok { border: none; background: var(--apply-bg); color: var(--apply-fg); }
.ok:hover { background: var(--accent); color: #fff; }
.no { border: 1px solid var(--line); background: transparent; color: var(--muted); }
.no:hover { background: var(--soft); color: var(--text); }
.more { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding-left: 14px; }
.skeleton { display: flex; align-items: center; gap: 10px; padding: 14px 10px 14px 14px; border-bottom: 1px solid var(--soft); }
.skeleton > div:first-child { flex: 1; display: flex; flex-direction: column; gap: 7px; }
.skeleton span { display: block; border-radius: 5px; background: var(--soft); }
.skeleton > div:last-child { width: 72px; height: 34px; border-radius: 8px; background: var(--soft); }
.state { display: flex; flex-direction: column; align-items: center; gap: 8px; padding: 36px 32px 28px; text-align: center; }
.state.with-toast { padding-bottom: 84px; }
.icon { width: 44px; height: 44px; display: inline-flex; align-items: center; justify-content: center; border-radius: 50%; }
.icon.good { background: var(--ok-bg); color: var(--ok); }
.icon.bad { background: var(--warn-bg); color: var(--warn); }
.state h2 { margin: 4px 0 0; font-size: 15px; font-weight: 650; }
.state p { margin: 0; max-width: 280px; font-size: 12.5px; color: var(--muted); }
.retry {
  margin-top: 8px; height: 34px; padding: 0 14px; border: 1px solid var(--line); border-radius: 8px; background: transparent;
  color: var(--text); font-size: 13px; font-weight: 500; cursor: pointer;
}
.retry:hover { background: var(--soft); }
.foot { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding: 6px 8px 6px 10px; border-top: 1px solid var(--line); }
.foot .quiet { height: 32px; color: var(--text); }
.foot .quiet.link { color: var(--link); }
.keys {
  display: flex; flex-wrap: wrap; align-items: center; gap: 6px 12px; padding: 8px 14px 10px 16px; border-top: 1px solid var(--soft);
  font-size: 11.5px; color: var(--muted);
}
kbd {
  display: inline-block; min-width: 14px; padding: 0 4px; border: 1px solid var(--line); border-radius: 4px; background: var(--kbd);
  color: var(--text); font-family: ui-monospace, "SF Mono", Menlo, Consolas, monospace; font-size: 10.5px; text-align: center;
}
.toast {
  position: absolute; left: 12px; right: 12px; bottom: 12px; display: flex; align-items: center; justify-content: space-between; gap: 12px;
  padding: 9px 8px 9px 14px; border-radius: 10px; background: var(--toast-bg); color: var(--toast-fg);
  box-shadow: 0 8px 20px rgba(16, 24, 40, 0.24); font-size: 13px;
}
.toast span { min-width: 0; }
.toast button {
  flex: none; height: 28px; padding: 0 8px; border: none; border-radius: 6px; background: transparent; color: var(--toast-action);
  font-size: 13px; font-weight: 600; cursor: pointer;
}
[hidden] { display: none !important; }
`;
