// Strips React's client runtime from the static export (pages have no client
// components), inlines small CSS, and writes _headers (cache, CSP) and _redirects.
import { createHash } from "node:crypto";
import { readdir, readFile, rm, writeFile, mkdir, stat } from "node:fs/promises";
import { join, relative } from "node:path";
import { gzipSync } from "node:zlib";
import { locales, localeAliases, removedLocales } from "../i18n/locales.ts";
import { moved } from "../lib/moved.ts";
import { SITE } from "../lib/paths.ts";
import { SPECULATION, THEME_INIT } from "../lib/trusted.ts";

export const OUT = "dist/client";
const INLINE_CSS_LIMIT = 15 * 1024; // gzip bytes (docs/WEBSITE_PLAN.md 6.2)
// Every way a page may open a script once the React runtime is stripped.
const SCRIPT_TAGS = ["<script>", '<script type="speculationrules">', '<script type="application/ld+json">'];

export async function walk(dir: string): Promise<string[]> {
  const out: string[] = [];
  for (const e of await readdir(dir, { withFileTypes: true })) {
    const p = join(dir, e.name);
    if (e.isDirectory()) out.push(...(await walk(p)));
    else out.push(p);
  }
  return out;
}

const sha256 = (s: string) => createHash("sha256").update(s).digest("base64");
const short = (s: string) => createHash("sha256").update(s).digest("hex").slice(0, 10);

// trailingSlash: true only makes the export write <path>/index.html, but the
// framework, like Next.js, also ends same-origin canonical, hreflang and
// og:url addresses with a slash, the root included. Page addresses have
// none (deploy/wrangler.jsonc), and the root is written https://ccam.dev.
const site = SITE.replace(/[.]/g, "\\.");
const metadataSlash = new RegExp(`(<link rel="(?:canonical|alternate)"[^>]*? href="${site}(?:/[^"]*?)?|<meta property="og:url" content="${site}(?:/[^"]*?)?)/"`, "g");
export function dropMetadataSlash(html: string): string {
  return html.replace(metadataSlash, '$1"');
}

async function main() {
  const files = await walk(OUT);
  const htmlFiles = files.filter((f) => f.endsWith(".html"));

  const siteJs = await readFile("scripts/client/site.js", "utf8");
  const siteJsPath = `/assets/site.${short(siteJs)}.js`;
  await mkdir(join(OUT, "assets"), { recursive: true });
  await writeFile(join(OUT, siteJsPath), siteJs);

  let cssHref = "";
  let css = "";
  const styleHashes = new Set<string>();

  for (const file of htmlFiles) {
    let html = await readFile(file, "utf8");
    // React client runtime: module scripts, modulepreloads and RSC bootstrap/payload scripts.
    html = html.replace(/<link rel="modulepreload"[^>]*\/?>/g, "");
    html = html.replace(/<script[^>]*\bsrc="\/_next\/[^"]*"[^>]*><\/script>/g, "");
    // The CSP allows two inline scripts, by the hash of what Shell writes and
    // never of what a page holds: text that reached a page as markup (release
    // notes, a translated page) cannot get itself allowed.
    for (const [, rules] of html.matchAll(/<script type="speculationrules">([\s\S]*?)<\/script>/g)) {
      if (rules !== SPECULATION) throw new Error(`${file}: speculation rules that Shell did not write`);
    }
    // Everything else inline is the vinext navigation runtime and RSC payload.
    html = html.replace(/<script>([\s\S]*?)<\/script>/g, (whole, body: string) => (body === THEME_INIT ? whole : ""));
    html = dropMetadataSlash(html);
    for (const [tag] of html.matchAll(/<script\b[^>]*>/gi)) {
      if (!SCRIPT_TAGS.includes(tag)) throw new Error(`${file}: unexpected ${tag}`);
    }

    const pageStyles = new Set<string>();
    let inline = false;
    const link = /<link rel="stylesheet"[^>]*href="(\/_next\/static\/css\/[^"]+\.css)"[^>]*\/?>/.exec(html);
    if (link) {
      if (!css) {
        cssHref = link[1];
        css = await readFile(join(OUT, cssHref), "utf8");
      }
      inline = gzipSync(css).length <= INLINE_CSS_LIMIT;
      if (inline) {
        styleHashes.add(sha256(css));
        pageStyles.add(sha256(css));
      }
      html = html.replace(link[0], inline ? `<style>${css}</style>` : `<link rel="stylesheet" href="${cssHref}"/>`);
    }
    // style="..." attributes need 'unsafe-hashes'.
    for (const [, value] of html.matchAll(/ style="([^"]*)"/g)) pageStyles.add(sha256(value.replace(/&quot;/g, '"')));
    // Style hashes go in each page's own meta CSP: the motion diagrams have
    // too many for _headers, where a line may not exceed 2000 characters.
    // The browser enforces this policy and the header's, so the stricter one wins.
    const styleSrc = [inline ? "" : "'self'", ...[...pageStyles].map((h) => `'sha256-${h}'`), "'unsafe-hashes'"].filter(Boolean).join(" ");
    const charset = '<meta charSet="utf-8"/>';
    if (!html.includes(charset)) throw new Error(`${file}: no ${charset} to put the CSP after`);
    html = html.replace(charset, `${charset}<meta http-equiv="Content-Security-Policy" content="style-src ${styleSrc}"/>`);
    html = html.replace("</head>", `<script src="${siteJsPath}" defer></script></head>`);
    await writeFile(file, html);
  }

  // Drop what only the client runtime needed.
  for (const f of files) {
    const rel = relative(OUT, f);
    if (rel.endsWith(".txt") && rel !== "robots.txt" && !rel.startsWith("llms")) await rm(f);
    if (rel.startsWith("_next/static/chunks/") || rel.endsWith("_buildManifest.js") || rel.endsWith("_ssgManifest.js")) await rm(f);
  }
  await rm(join(OUT, ".vite"), { recursive: true, force: true });
  await rm(join(OUT, "vinext-client-entry-manifest.json"), { force: true });
  if (styleHashes.size) await rm(join(OUT, cssHref), { force: true });

  const scriptHashes = [THEME_INIT, SPECULATION].map((s) => `'sha256-${sha256(s)}'`).join(" ");
  const csp = [
    "default-src 'self'",
    // Cloudflare Web Analytics, injected at the edge (plan section 9); it reports to same-origin /cdn-cgi/rum.
    `script-src 'self' https://static.cloudflareinsights.com ${scriptHashes}`,
    // Styles are limited by each page's meta CSP; a hash here would make browsers ignore 'unsafe-inline'.
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data:",
    "font-src 'self'",
    "connect-src 'self'",
    "base-uri 'none'",
    "form-action 'none'",
    "frame-ancestors 'none'",
    "object-src 'none'",
  ].join("; ");

  // Files that never change under their name stay in the browser for a year. Each
  // is named: a rule for the folder would also keep a 404, and while a deploy
  // spreads a new page can ask a server that does not have the new script yet.
  const FOLDERS = ["assets", "_next/static", "fonts"];
  const kept = (await walk(OUT)).map((f) => relative(OUT, f)).filter((f) => FOLDERS.some((d) => f.startsWith(`${d}/`)));
  const cache = (path: string, value: string) => `/${path}\n  ! Cache-Control\n  Cache-Control: ${value}\n`;

  await writeFile(
    join(OUT, "_headers"),
    `/*
  Content-Security-Policy: ${csp}
  Strict-Transport-Security: max-age=31536000; includeSubDomains
  X-Content-Type-Options: nosniff
  Referrer-Policy: strict-origin-when-cross-origin
  Permissions-Policy: accelerometer=(), browsing-topics=(), camera=(), display-capture=(), geolocation=(), gyroscope=(), interest-cohort=(), magnetometer=(), microphone=(), payment=(), usb=()
  Cross-Origin-Opener-Policy: same-origin
  X-Frame-Options: DENY
  Cache-Control: public, max-age=0, s-maxage=86400, stale-while-revalidate=604800
  Link: </fonts/newsreader.woff2>; rel=preload; as=font; type=font/woff2; crossorigin

${FOLDERS.map((d) => cache(`${d}/*`, "no-store")).join("")}${kept.map((f) => cache(f, "public, max-age=31536000, immutable")).join("")}/og/*
  ! Cache-Control
  Cache-Control: public, max-age=86400
/*.md
  Content-Type: text/markdown; charset=utf-8
/llms.txt
  Content-Type: text/plain; charset=utf-8
/llms-full.txt
  Content-Type: text/plain; charset=utf-8
`,
  );

  // Locale aliases and the duplicate English landing page.
  const codes = new Set(locales.map((l) => l.code));
  const lines = ["/en/ / 301", "/en / 301", "/index.html / 301", "/sitemap.xml /sitemap-index.xml 301"];
  // Merged pages (lib/moved.ts) send their old address, and its Markdown
  // copy, to the page they became.
  for (const { from, to } of moved) {
    for (const { code } of locales) {
      lines.push(`/${code}/${from}/ /${code}/${to} 301`, `/${code}/${from} /${code}/${to} 301`, `/${code}/${from}.md /${code}/${to}.md 301`);
    }
  }
  // Languages the site no longer has move to the same page in English, in one
  // step with or without the slash; the rest follows with the splats below.
  for (const code of removedLocales) {
    lines.push(`/${code}/ / 301`, `/${code} / 301`, `/${code}/index.md /index.md 301`, `/${code}/llms.txt /llms.txt 301`);
    for (const { from, to } of moved) {
      lines.push(`/${code}/${from}/ /en/${to} 301`, `/${code}/${from} /en/${to} 301`, `/${code}/${from}.md /en/${to}.md 301`);
    }
  }
  // Page addresses have no trailing slash. html_handling drops one with a
  // 307; search engines should see a permanent redirect from the old
  // address instead. Static rules go before the splats: any rule after a
  // splat counts against the 100 dynamic rules.
  for (const f of htmlFiles) {
    const dir = relative(OUT, f).replace(/\/?index\.html$/, "");
    if (!f.endsWith("index.html") || !dir || dir === "en" || dir === "404") continue;
    lines.push(`/${dir}/ /${dir} 301`);
  }
  // Language aliases: the alias itself reaches the language in one step,
  // with or without the slash (the splat would keep the slash). Static, so
  // before the splats.
  const aliases: [string, string][] = Object.entries(localeAliases).filter(([, code]) => codes.has(code));
  for (const l of locales) {
    if (l.code !== l.code.toLowerCase()) continue;
    const upper = l.code.replace(/-([a-z]+)$/, (_, r: string) => "-" + r.toUpperCase());
    if (upper !== l.code) aliases.push([upper, l.code]);
  }
  for (const [alias, code] of aliases) lines.push(`/${alias}/ ${code === "en" ? "/" : `/${code}`} 301`, `/${alias} ${code === "en" ? "/" : `/${code}`} 301`);
  for (const [alias, code] of aliases) lines.push(`/${alias}/* /${code}/:splat 301`);
  // No two of these match the same address: on Cloudflare a splat won over the
  // placeholder rules written before it, which "wrangler dev" does not show.
  for (const code of removedLocales) {
    for (const page of [":section/:slug", ":section"]) lines.push(`/${code}/${page}/ /en/${page} 301`, `/${code}/${page} /en/${page} 301`);
  }
  await writeFile(join(OUT, "_redirects"), lines.join("\n") + "\n");

  // IndexNow proves site ownership with a key file at the root.
  const key = process.env.INDEXNOW_KEY;
  if (key && /^[a-zA-Z0-9-]{8,128}$/.test(key)) await writeFile(join(OUT, `${key}.txt`), key);

  const cssSize = css ? gzipSync(css).length : 0;
  console.log(`finalize: ${htmlFiles.length} pages, CSS ${cssSize} B gzip (${styleHashes.size ? "inlined" : "linked"}), ${siteJsPath} ${gzipSync(siteJs).length} B gzip`);
  void stat;
}

if (import.meta.main) await main();
