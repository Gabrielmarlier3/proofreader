import { build } from "esbuild";
import { cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";

// Reads the origins of a self-hosted server whose access is granted at install, instead of on the first save.
function hostPermissions() {
  const listed = (process.env.PROOFREADER_HOST_PERMISSIONS ?? "").split(",").map((v) => v.trim()).filter(Boolean);
  return listed.map((value) => {
    const url = new URL(value);
    const loopback = url.protocol === "http:" && (url.hostname === "127.0.0.1" || url.hostname === "localhost");
    if (url.protocol !== "https:" && !loopback) throw new Error("PROOFREADER_HOST_PERMISSIONS takes https origins, or http on the loopback for tests");
    return `${url.origin}/*`;
  });
}

const granted = hostPermissions();
rmSync("dist", { recursive: true, force: true });
mkdirSync("dist", { recursive: true });

const common = { bundle: true, outdir: "dist", target: "chrome120", logLevel: "warning" };
await build({ ...common, entryPoints: { background: "src/background.ts" }, format: "esm" });
await build({
  ...common,
  entryPoints: { content: "src/content/index.ts", popup: "src/popup/popup.ts", options: "src/options/options.ts" },
  format: "iife",
});

const manifest = JSON.parse(readFileSync("static/manifest.json", "utf8"));
manifest.version = process.env.PROOFREADER_VERSION ?? readFileSync("../VERSION", "utf8").trim();
manifest.host_permissions = granted;
writeFileSync("dist/manifest.json", JSON.stringify(manifest, null, 2) + "\n");
for (const file of ["popup.html", "options.html", "ui.css", "panel.css", "icons", "_locales"]) {
  cpSync(`static/${file}`, `dist/${file}`, { recursive: true });
}
console.log(granted.length ? `built dist/ with access to ${granted.join(", ")}` : "built dist/");
