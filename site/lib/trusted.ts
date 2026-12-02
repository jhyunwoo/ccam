// What the build treats as safe to put in a page without escaping: the two
// inline scripts (the only ones the CSP allows), and filters for HTML that
// comes from text other people write.

/** Applies the saved theme before first paint. */
export const THEME_INIT = `try{var t=localStorage.getItem("ccam-theme");if(t)document.documentElement.dataset.theme=t}catch(e){}`;

export const SPECULATION = JSON.stringify({ prerender: [{ where: { href_matches: "/*" }, eagerness: "moderate" }] });

/** A value inside a double-quoted HTML attribute. */
export const attr = (s: string) => s.replace(/&(?![a-z]+;|#\d+;)/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

// The tags marked writes for plain Markdown, exactly as it writes them.
const SAFE_TAG = /^<\/?(?:p|ul|ol|li|h[1-6]|pre|code|strong|em|del|blockquote|br|hr|table|thead|tbody|tr|th|td)>|^<code class="language-[a-z0-9-]+">|^<a href="https:\/\/[^"<>\s]*">|^<\/a>/;

/** Release notes are commit subjects and whatever the release editor holds,
 *  so the HTML made from them is not trusted: the tags above stay, and every
 *  other "<" is shown as text (a script, an event handler, a link that is
 *  not https). */
export function safeNotes(html: string): string {
  return html.replace(/</g, (lt, i: number) => (SAFE_TAG.test(html.slice(i, i + 2100)) ? lt : "&lt;"));
}
