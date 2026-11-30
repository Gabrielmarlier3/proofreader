export const overlayCss = `
:host { all: initial; }
.layer { position: fixed; inset: 0; pointer-events: none; z-index: 2147483646; }
.scratch { position: fixed; left: 0; top: 0; width: 0; height: 0; overflow: visible; visibility: hidden; }
.line { position: fixed; height: 2px; border-radius: 1px; pointer-events: none; }
.line.spelling { background: #e5484d; }
.line.grammar, .line.punctuation { background: #f59e0b; }
.mark { position: fixed; pointer-events: none; border-radius: 2px; background: rgba(229, 72, 77, 0.16); }
.badge {
  position: fixed; pointer-events: auto; box-sizing: border-box; min-width: 20px; height: 20px; padding: 0 6px;
  border: none; border-radius: 10px; color: #fff; background: #e5484d; cursor: pointer;
  font: 600 11px/20px system-ui, -apple-system, "Segoe UI", Roboto, sans-serif; text-align: center;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.3);
}
.badge.checking { background: #8b8d98; }
.badge.error { background: #60646c; }
.card, .panel {
  position: fixed; pointer-events: auto; box-sizing: border-box; width: max-content; max-width: 320px;
  padding: 10px 12px; border: 1px solid #d9d9e0; border-radius: 8px; background: #fff; color: #1c2024;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.18); font: 13px/1.45 system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
}
.kind { margin: 0 0 6px; color: #80838d; font-size: 11px; font-weight: 600; letter-spacing: 0.04em; text-transform: uppercase; }
.fix { display: flex; flex-wrap: wrap; align-items: baseline; gap: 6px 8px; }
.original { color: #80838d; text-decoration: line-through; overflow-wrap: anywhere; }
.apply {
  padding: 3px 8px; border: none; border-radius: 6px; color: #fff; background: #0d74ce; cursor: pointer;
  font: inherit; font-weight: 600; overflow-wrap: anywhere; text-align: left;
}
.apply:hover { background: #0b68b8; }
.reason { margin: 8px 0 0; }
.actions { display: flex; justify-content: flex-end; margin-top: 6px; }
.ignore { padding: 2px 4px; border: none; background: none; color: #80838d; cursor: pointer; font: inherit; font-size: 12px; }
.ignore:hover { color: #1c2024; }
.panel ul { max-height: 320px; margin: 0; padding: 0; overflow: auto; list-style: none; }
.panel li + li { margin-top: 10px; padding-top: 10px; border-top: 1px solid #e8e8ec; }
.panel .message { margin: 0; }
@media (prefers-color-scheme: dark) {
  .card, .panel { border-color: #363a3f; background: #18191b; color: #edeef0; }
  .ignore:hover { color: #edeef0; }
  .panel li + li { border-top-color: #2e3135; }
}
`;
