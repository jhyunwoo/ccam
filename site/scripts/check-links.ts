// Internal links, assets and #fragments resolve in the build, and every page
// is listed once in the docs sidebar. External links are not checked, to keep
// this check offline.
import { existsSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";
import { nav } from "../lib/nav.ts";
import { SITE } from "../lib/paths.ts";
import { fail, htmlFile, OUT, sourcePages, walk } from "./lib.ts";

const errors: string[] = [];
const listed: string[] = nav.flatMap((g) => [...g.pages]);
const english = sourcePages().filter((p) => p.locale === "en").map((p) => `${p.section}/${p.slug}`);
for (const id of english) {
  const n = listed.filter((x) => x === id).length;
  if (n !== 1) errors.push(`lib/nav.ts lists ${id} ${n} times (expected once)`);
}
for (const id of listed) if (!english.includes(id)) errors.push(`lib/nav.ts lists ${id}, which has no English page`);
const ok = (path: string) => {
  const p = decodeURIComponent(path.split("#")[0].split("?")[0]);
  if (!p) return true;
  return (existsSync(join(OUT, p)) && statSync(join(OUT, p)).isFile()) || existsSync(join(OUT, p, "index.html"));
};
const ids = new Map<string, Set<string>>();
const idsOf = (path: string) => {
  const file = join(OUT, decodeURIComponent(path), "index.html");
  if (!ids.has(file)) ids.set(file, existsSync(file) ? new Set([...readFileSync(file, "utf8").matchAll(/\sid="([^"]+)"/g)].map((m) => m[1])) : new Set());
  return ids.get(file)!;
};
for (const f of (await walk(OUT)).filter((f) => f.endsWith(".html"))) {
  const html = readFileSync(f, "utf8");
  for (const [, attr, url] of html.matchAll(/\s(href|src)="(\/[^"]*)"/g)) {
    if (url.startsWith("//")) continue;
    if (!ok(url)) errors.push(`${relative(OUT, f)}: ${attr}=${url}`);
    const [path, hash] = url.split("#");
    // Page addresses drop the trailing slash (deploy/wrangler.jsonc); a link
    // to "/ko/" would go through a redirect.
    const bare = path.split("?")[0];
    if (attr === "href" && bare !== "/" && bare.endsWith("/")) errors.push(`${relative(OUT, f)}: href=${url} ends with /`);
    if (hash && existsSync(htmlFile(decodeURIComponent(bare))) && !idsOf(bare).has(decodeURIComponent(hash))) errors.push(`${relative(OUT, f)}: no #${hash} on ${path}`);
  }
}
// Absolute links to the site itself (release notes on the changelog) follow
// the same rule; their files are not checked, as /install.sh is the Worker's.
for (const f of (await walk(OUT)).filter((f) => f.endsWith(".html"))) {
  for (const [, path] of readFileSync(f, "utf8").matchAll(new RegExp(`\\shref="${SITE.replace(/[.]/g, "\\.")}(/[^"]*)"`, "g"))) {
    const bare = path.split("#")[0].split("?")[0];
    if (bare !== "/" && bare.endsWith("/")) errors.push(`${relative(OUT, f)}: href=${SITE}${path} ends with /`);
  }
}
fail(errors, "links");
