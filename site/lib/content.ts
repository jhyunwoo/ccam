// A page exists in a locale only when its file does: untranslated pages are
// not generated and never fall back to English (docs/WEBSITE_PLAN.md 5.3).
import { Marked, type Tokens } from "marked";
import { splitFrontMatter } from "./frontmatter";
import { headingIds, slugify } from "./headings";
import { nav, type GroupKey } from "./nav";
import { locales, type Locale } from "../i18n/locales";
import { pagePath } from "./paths";
import { attr } from "./trusted";

export type Section = "docs" | "guides" | "features" | "compare" | "blog";
export const sections: Section[] = ["docs", "guides", "features", "compare", "blog"];

export type FrontMatter = {
  title: string;
  metaTitle?: string; // search-result title when the short title (headings, sidebar) says too little
  description: string;
  updated: string; // YYYY-MM-DD
  published?: string; // YYYY-MM-DD, English pages only; translations use it too
  order: number;
  ccam?: string;
  claude?: string;
  translation?: "source" | "machine" | "reviewed";
  sourceHash?: string; // hash of the English source this translation was made from
};

export type Page = FrontMatter & {
  locale: string;
  section: Section;
  slug: string;
  markdown: string; // body without front matter
  file: string; // repository-relative path, for edit links
};

const raw = import.meta.glob<string>("../content/*/*/*.md", { query: "?raw", import: "default", eager: true });

const all: Page[] = Object.entries(raw).map(([path, source]) => {
  const [, locale, section, file] = /content\/([^/]+)\/([^/]+)\/([^/]+)\.md$/.exec(path)!;
  const { data, body } = splitFrontMatter<FrontMatter>(source);
  return { ...data, updated: String(data.updated), locale, section: section as Section, slug: file, markdown: body, file: `site/content/${locale}/${section}/${file}.md` };
});

export function getPages(locale: string, section?: Section): Page[] {
  return all
    .filter((p) => p.locale === locale && (!section || p.section === section))
    .sort((a, b) => a.order - b.order || a.slug.localeCompare(b.slug));
}

export function getPage(locale: string, section: Section, slug: string): Page | undefined {
  return all.find((p) => p.locale === locale && p.section === section && p.slug === slug);
}

/** Locales in which a page exists, in locale-list order. */
export function pageLocales(section: Section, slug: string): Locale[] {
  return locales.filter((l) => getPage(l.code, section, slug));
}

export function allPages(): Page[] {
  return all;
}

/** The sidebar groups of a locale, keeping only pages that exist in it. */
export function navGroups(locale: string): { key: GroupKey; pages: Page[] }[] {
  return nav
    .map((g) => ({
      key: g.key,
      pages: g.pages.map((id) => {
        const [section, slug] = id.split("/");
        return getPage(locale, section as Section, slug);
      }).filter((p): p is Page => !!p),
    }))
    .filter((g) => g.pages.length);
}

export type Heading = { id: string; text: string; depth: number };

/** Internal links go to the same locale when the page exists there, else to
 *  English. Code stays left-to-right inside right-to-left pages. */
/** Heading anchors come from the English heading at the same position, so
 *  "/docs/install#uninstall" works in every language. */
function englishIds(page: Pick<Page, "section" | "slug">): string[] {
  const en = getPage("en", page.section, page.slug);
  return en ? headingIds(en.markdown) : [];
}

export function renderMarkdown(page: Pick<Page, "locale" | "markdown" | "section" | "slug">, labels: { copy: string; copied: string; manual: string }): { html: string; headings: Heading[] } {
  const headings: Heading[] = [];
  const ids = englishIds(page);
  const marked = new Marked({
    gfm: true,
    renderer: {
      heading({ tokens, depth }: Tokens.Heading) {
        const text = this.parser.parseInline(tokens);
        const id = ids[headings.length] ?? slugify(text);
        headings.push({ id, text: text.replace(/<[^>]+>/g, ""), depth });
        return `<h${depth} id="${id}">${text}</h${depth}>\n`;
      },
      code({ text, lang }: Tokens.Code) {
        const escaped = text.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
        const copy = lang === "sh" || lang === "bash" || lang === "console";
        return `<div class="code"><pre dir="ltr" tabindex="0"><code${lang ? ` data-lang="${attr(lang)}"` : ""}>${escaped}</code></pre>${copy ? `<button type="button" class="copy" data-copy data-copied="${attr(labels.copied)}" data-manual="${attr(labels.manual)}" hidden>${attr(labels.copy)}</button>` : ""}</div>\n`;
      },
      codespan({ text }: Tokens.Codespan) {
        // marked passes inline code unescaped: "ccam <name>" must not become a tag.
        const escaped = text.replace(/&(?![a-z]+;|#\d+;)/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
        return `<code dir="ltr">${escaped}</code>`;
      },
      html({ text }: Tokens.HTML | Tokens.Tag) {
        // Pages are Markdown only. Raw HTML in a page or its translation is
        // refused, so a page cannot carry a tag, a link or a script that the
        // checks against the English page would not see.
        if (!/^<!-- (commands|motion:[a-z0-9-]+) -->\s*$/.test(text)) throw new Error(`${page.locale}/${page.section}/${page.slug}: raw HTML is not allowed in a page: ${text.trim().slice(0, 80)}`);
        return text;
      },
      link({ href, title, tokens }: Tokens.Link) {
        const text = this.parser.parseInline(tokens);
        let target = href;
        const internal = /^\/(docs|guides|features|compare|blog)\/([a-z0-9-]+)\/?(#.*)?$/.exec(href);
        if (internal) {
          const [, section, slug, hash = ""] = internal;
          const locale = getPage(page.locale, section as Section, slug) ? page.locale : "en";
          target = pagePath(locale, section, slug) + hash;
        }
        const ext = /^https?:/.test(target);
        return `<a href="${attr(target)}"${title ? ` title="${attr(title)}"` : ""}${ext ? ' rel="noopener"' : ""}>${text}</a>`;
      },
    },
  });
  const html = (marked.parse(page.markdown, { async: false }) as string).replace(/<th>/g, '<th scope="col">').replace(/<table>/g, '<table tabindex="0">');
  return { html, headings };
}

/** Plain text of Markdown: rendered, then stripped of tags, so `CLAUDE_CONFIG_DIR`
 *  and `<name>` keep their underscores and angle brackets. */
function plainText(md: string): string {
  const html = new Marked().parse(md.replace(/```[\s\S]*?```/g, ""), { async: false }) as string;
  return html
    .replace(/<\/(p|li|h\d|td|th|blockquote)>|<br\s*\/?>/g, " ")
    .replace(/<[^>]+>/g, "")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&amp;/g, "&")
    .replace(/\s+/g, " ")
    .trim();
}

/** Question/answer pairs from a FAQ page: each "## question" and the text below it. */
export function faqEntries(page: Page): { question: string; answer: string }[] {
  const out: { question: string; answer: string }[] = [];
  const parts = page.markdown.split(/^## /m).slice(1);
  for (const part of parts) {
    const [question, ...rest] = part.split("\n");
    out.push({ question: plainText(question), answer: plainText(rest.join("\n")) });
  }
  return out;
}
