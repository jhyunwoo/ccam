export const SITE = "https://ccam.dev";
export const REPO = "https://github.com/jhyunwoo/ccam";

/** Landing pages: English lives at "/", the others at "/<locale>". Page
 *  addresses have no trailing slash (deploy/wrangler.jsonc). */
export function homePath(locale: string): string {
  return locale === "en" ? "/" : `/${locale}`;
}

export function pagePath(locale: string, section: string, slug?: string): string {
  return slug ? `/${locale}/${section}/${slug}` : `/${locale}/${section}`;
}

/** The absolute address of a path. The root is written https://ccam.dev,
 *  without the slash, like every other page address. */
export function abs(path: string): string {
  return path === "/" ? SITE : SITE + path;
}
