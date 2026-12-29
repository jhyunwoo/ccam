// Every expected page exists as a static file and nothing needs a server:
// no route templates in the output, no client runtime left behind
// (stands in for Next.js's ensureStatic until vinext supports it).
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, relative } from "node:path";
import { localeAliases, removedLocales } from "../i18n/locales.ts";
import { moved } from "../lib/moved.ts";
import { homePath, REPO, SITE } from "../lib/paths.ts";
import { builtLocales, fail, htmlFile, OUT, routes, walk } from "./lib.ts";

const errors: string[] = [];
for (const r of routes()) if (!existsSync(htmlFile(r.path))) errors.push(`missing ${r.path}`);
for (const f of await walk(OUT)) {
  const rel = relative(OUT, f);
  if (/\[[^\]]+\]/.test(rel)) errors.push(`route template in output: ${rel}`);
  if (rel.startsWith("_next/static/chunks/")) errors.push(`client runtime chunk left: ${rel}`);
  if (rel.endsWith(".html")) {
    const html = readFileSync(f, "utf8");
    if (/src="\/_next\//.test(html) || html.includes("vinext.navigationRuntime")) errors.push(`client runtime referenced in ${rel}`);
    const footer = /<footer[\s\S]*<\/footer>/.exec(html)?.[0] ?? "";
    if (!footer.includes("© 2026 Moveto Team")) errors.push(`no copyright line in the footer of ${rel}`);
    if (!footer.includes(`href="${REPO}"`)) errors.push(`no GitHub link in the footer of ${rel}`);
  }
}
for (const f of ["404.html", "_headers", "_redirects", "robots.txt", "sitemap-index.xml", "llms.txt", "llms-full.txt"]) {
  if (!existsSync(`${OUT}/${f}`)) errors.push(`missing ${f}`);
}
// robots.txt uses only directives Lighthouse 13 accepts. Lighthouse CI
// (12.6.1) predates content-signal, so lighthouserc.json skips its
// robots-txt audit and this check stands in for it.
const ROBOTS_DIRECTIVES = new Set(["user-agent", "allow", "disallow", "sitemap", "crawl-delay", "clean-param", "host", "request-rate", "visit-time", "noindex", "content-signal"]);
if (existsSync(`${OUT}/robots.txt`)) {
  let group = false;
  readFileSync(`${OUT}/robots.txt`, "utf8").split("\n").forEach((raw, i) => {
    const line = raw.replace(/#.*/, "").trim();
    if (!line) return;
    const m = /^([a-z-]+)\s*:\s*(.*)$/i.exec(line);
    const name = m?.[1].toLowerCase();
    if (!m || !ROBOTS_DIRECTIVES.has(name!)) errors.push(`robots.txt line ${i + 1} is not a known directive: ${raw}`);
    else if (name === "user-agent") group = true;
    else if ((name === "allow" || name === "disallow" || name === "content-signal") && !group) errors.push(`robots.txt line ${i + 1} is outside any User-agent group: ${raw}`);
  });
}
// A year in the browser's cache is for files that exist, by name: a rule for a
// folder also keeps the 404 that a file can get while a deploy spreads.
if (existsSync(`${OUT}/_headers`)) {
  const rules = readFileSync(`${OUT}/_headers`, "utf8").split(/\n(?=\/)/);
  const kept = rules.filter((r) => r.includes("immutable")).map((r) => r.split("\n")[0]);
  for (const path of kept) if (path.includes("*") || !existsSync(`${OUT}${path}`)) errors.push(`_headers keeps ${path} for a year, which is not a file`);
  for (const f of await walk(OUT)) {
    const path = `/${relative(OUT, f)}`;
    if (/^\/(assets|_next\/static|fonts)\//.test(path) && !kept.includes(path)) errors.push(`_headers does not let browsers keep ${path}`);
  }
}
// Cloudflare rejects the whole deploy when a _headers line is longer than this.
if (existsSync(`${OUT}/_headers`)) {
  readFileSync(`${OUT}/_headers`, "utf8").split("\n").forEach((line, i) => {
    if (line.length > 2000) errors.push(`_headers line ${i + 1} is ${line.length} characters (Cloudflare allows 2000)`);
  });
}
// Cloudflare silently skips _redirects rules past its limits: 2000 static and
// 100 dynamic, where a static rule after a splat or placeholder counts as dynamic.
if (existsSync(`${OUT}/_redirects`)) {
  let statics = 0;
  let dynamics = 0;
  for (const line of readFileSync(`${OUT}/_redirects`, "utf8").split("\n").filter(Boolean)) {
    if (/[*:]/.test(line.split(" ")[0]) || dynamics) dynamics++;
    else statics++;
  }
  if (statics > 2000) errors.push(`_redirects has ${statics} static rules (Cloudflare allows 2000)`);
  if (dynamics > 100) errors.push(`_redirects has ${dynamics} rules after the first splat (Cloudflare allows 100); put static rules first`);
}
// A merged page sends its old address, with and without the slash, and its
// Markdown copy to the new page as static 301s in every built language, and
// no language may still have the old page (lib/moved.ts).
const lines = existsSync(`${OUT}/_redirects`) ? readFileSync(`${OUT}/_redirects`, "utf8").split("\n") : [];
const splat = lines.findIndex((line) => /[*:]/.test(line.split(" ")[0]));
const staticRules = new Set(splat < 0 ? lines : lines.slice(0, splat));
for (const { from, to } of moved) {
  for (const { code } of builtLocales()) {
    for (const rule of [`/${code}/${from}/ /${code}/${to} 301`, `/${code}/${from} /${code}/${to} 301`, `/${code}/${from}.md /${code}/${to}.md 301`]) {
      if (!staticRules.has(rule)) errors.push(`_redirects lacks ${rule}`);
    }
  }
  for (const code of readdirSync("content")) {
    if (existsSync(`content/${code}/${from}.md`)) errors.push(`content/${code}/${from}.md still exists; ${from} moved to ${to}`);
  }
}
// Page addresses drop the trailing slash (deploy/wrangler.jsonc). The old
// address of every page, with the slash, moves to it with a static 301.
for (const f of await walk(OUT)) {
  if (!f.endsWith("/index.html")) continue;
  const dir = relative(OUT, dirname(f));
  if (!dir || dir === "en" || dir === "404") continue;
  if (!staticRules.has(`/${dir}/ /${dir} 301`)) errors.push(`_redirects lacks /${dir}/ /${dir} 301`);
}
// Every static rule reaches a page in one step: its destination is a page
// or file the site serves, no other rule starts there (a chain, or a loop),
// and it does not end in a slash (drop-trailing-slash would move it again).
const sources = new Set([...staticRules].map((rule) => rule.split(" ")[0]));
const served = (path: string) => (path === "/" ? existsSync(`${OUT}/index.html`) : existsSync(`${OUT}${path}/index.html`) || (existsSync(`${OUT}${path}`) && !existsSync(`${OUT}${path}/`)));
for (const rule of staticRules) {
  const [from, to] = rule.split(" ");
  if (!to || /^https?:/.test(to)) continue;
  const path = to.replace(/[?#].*$/, "");
  if (sources.has(path)) errors.push(`_redirects sends ${from} to ${path}, which redirects again`);
  else if (path !== "/" && path.endsWith("/")) errors.push(`_redirects sends ${from} to ${path}, which ends in a slash and redirects again`);
  else if (!served(path)) errors.push(`_redirects sends ${from} to ${path}, which is not a page`);
}
// A language alias (/zh-cn, /zh-cn/, /zh-Hans/) reaches its language in one
// 301; the splat after it would keep the slash and need a second one.
const built = new Set(builtLocales().map((l) => l.code));
const aliases = [...Object.entries(localeAliases), ...[...built].map((c) => [c.replace(/-([a-z]+)$/, (_, r: string) => "-" + r.toUpperCase()), c])];
for (const [alias, code] of aliases) {
  if (!built.has(code) || alias === code) continue;
  for (const from of [`/${alias}/`, `/${alias}`]) {
    if (!staticRules.has(`${from} ${homePath(code)} 301`)) errors.push(`_redirects lacks ${from} ${homePath(code)} 301`);
  }
}
// A removed language leaves nothing behind but redirects to English: one step
// for its pages with and without the slash, static ones before the splats.
for (const code of removedLocales) {
  if (built.has(code) || existsSync(`content/${code}`) || existsSync(`${OUT}/${code}`)) errors.push(`${code} is a removed language but still has pages`);
  const merged = moved.flatMap(({ from, to }) => [`/${code}/${from}/ /en/${to} 301`, `/${code}/${from} /en/${to} 301`, `/${code}/${from}.md /en/${to}.md 301`]);
  for (const rule of [`/${code}/ / 301`, `/${code} / 301`, `/${code}/index.md /index.md 301`, `/${code}/llms.txt /llms.txt 301`, ...merged]) {
    if (!staticRules.has(rule)) errors.push(`_redirects lacks ${rule}`);
  }
  for (const page of [":section/:slug", ":section"]) {
    for (const rule of [`/${code}/${page}/ /en/${page} 301`, `/${code}/${page} /en/${page} 301`]) if (!lines.includes(rule)) errors.push(`_redirects lacks ${rule}`);
  }
  if (lines.some((rule) => rule.startsWith(`/${code}/* `))) errors.push(`_redirects has a splat for /${code}/, which Cloudflare prefers to the one-step rules`);
}
// The site writes its root address as https://ccam.dev, without the slash
// (canonical, hreflang, og:url, JSON-LD, sitemaps, llms.txt).
const rootSlash = new RegExp(`${SITE.replace(/[.]/g, "\\.")}/(?=["'<)\\s\\]]|$)`, "m");
for (const f of await walk(OUT)) {
  if (!/\.(html|xml|txt|md|json)$/.test(f)) continue;
  if (rootSlash.test(readFileSync(f, "utf8"))) errors.push(`${relative(OUT, f)} writes ${SITE}/ for the root address`);
}
fail(errors, "static");
