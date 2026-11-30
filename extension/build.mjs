import { build } from "esbuild";
import { cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";

const serverUrl = process.env.PROOFREADER_SERVER_URL ?? "";
const keyFile = process.env.PROOFREADER_ACCESS_KEY_FILE ?? "";

// Reads the address and the key given at build time, which never enter the repository.
function bakedConfig() {
  if (!serverUrl) return null;
  const url = new URL(serverUrl);
  const loopback = url.protocol === "http:" && (url.hostname === "127.0.0.1" || url.hostname === "localhost");
  if (url.protocol !== "https:" && !loopback) throw new Error("PROOFREADER_SERVER_URL must use https, or http on the loopback for tests");
  const origin = url.origin;
  const accessKey = keyFile ? readFileSync(keyFile, "utf8").trim() : "";
  return { serverUrl: origin, accessKey };
}

const config = bakedConfig();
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
if (process.env.PROOFREADER_VERSION) manifest.version = process.env.PROOFREADER_VERSION;
if (config) manifest.host_permissions = [`${config.serverUrl}/*`];
writeFileSync("dist/manifest.json", JSON.stringify(manifest, null, 2) + "\n");
writeFileSync("dist/config.json", JSON.stringify(config ?? { serverUrl: "", accessKey: "" }) + "\n");
for (const file of ["popup.html", "options.html", "panel.css", "icons", "_locales"]) {
  cpSync(`static/${file}`, `dist/${file}`, { recursive: true });
}
console.log(config ? `built dist/ for ${config.serverUrl}` : "built dist/ without a server; set it in the options page");
