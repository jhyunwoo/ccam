// `font` "brand" uses the subset Latin web font; every other stack is system
// fonts, so no multi-megabyte CJK or Arabic font is ever downloaded.
export type Font = "brand" | "latin-ext" | "cyrillic" | "ja" | "ko" | "zh-hans" | "zh-hant" | "arabic" | "thai";

export type Locale = {
  code: string; // URL segment
  lang: string; // BCP 47 for <html lang> and hreflang
  og: string; // og:locale
  dir: "ltr" | "rtl";
  phase: 1 | 2;
  font: Font;
};

export const locales: Locale[] = [
  { code: "en", lang: "en", og: "en_US", dir: "ltr", phase: 1, font: "brand" },
  { code: "zh-hans", lang: "zh-Hans", og: "zh_CN", dir: "ltr", phase: 1, font: "zh-hans" },
  { code: "zh-hant", lang: "zh-Hant", og: "zh_TW", dir: "ltr", phase: 1, font: "zh-hant" },
  { code: "es", lang: "es", og: "es_ES", dir: "ltr", phase: 1, font: "brand" },
  { code: "ar", lang: "ar", og: "ar_AR", dir: "rtl", phase: 1, font: "arabic" },
  { code: "fr", lang: "fr", og: "fr_FR", dir: "ltr", phase: 1, font: "brand" },
  { code: "pt-br", lang: "pt-BR", og: "pt_BR", dir: "ltr", phase: 1, font: "brand" },
  { code: "ru", lang: "ru", og: "ru_RU", dir: "ltr", phase: 1, font: "cyrillic" },
  { code: "de", lang: "de", og: "de_DE", dir: "ltr", phase: 1, font: "brand" },
  { code: "ja", lang: "ja", og: "ja_JP", dir: "ltr", phase: 1, font: "ja" },
  { code: "ko", lang: "ko", og: "ko_KR", dir: "ltr", phase: 1, font: "ko" },
  { code: "vi", lang: "vi", og: "vi_VN", dir: "ltr", phase: 1, font: "latin-ext" },
  { code: "tr", lang: "tr", og: "tr_TR", dir: "ltr", phase: 1, font: "latin-ext" },
  { code: "it", lang: "it", og: "it_IT", dir: "ltr", phase: 1, font: "brand" },
  { code: "th", lang: "th", og: "th_TH", dir: "ltr", phase: 2, font: "thai" },
  { code: "pl", lang: "pl", og: "pl_PL", dir: "ltr", phase: 2, font: "latin-ext" },
  { code: "uk", lang: "uk", og: "uk_UA", dir: "ltr", phase: 2, font: "cyrillic" },
];

export const defaultLocale = locales[0];

export function getLocale(code: string): Locale | undefined {
  return locales.find((l) => l.code === code);
}

/** The language's own name, e.g. "한국어" for ko. */
export function nativeName(l: Locale): string {
  const name = new Intl.DisplayNames([l.lang], { type: "language" }).of(l.lang) ?? l.code;
  return name.charAt(0).toLocaleUpperCase(l.lang) + name.slice(1);
}

/** Aliases that redirect to a canonical locale code (written to _redirects). */
export const localeAliases: Record<string, string> = {
  "zh": "zh-hans", "zh-cn": "zh-hans", "zh-sg": "zh-hans", "zh-tw": "zh-hant", "zh-hk": "zh-hant",
  "pt": "pt-br", "en-us": "en", "en-gb": "en", "es-mx": "es", "fr-fr": "fr", "de-de": "de",
  "ja-jp": "ja", "ko-kr": "ko",
};

/** Languages the site had until 2026-12-29, and two of their aliases. Their
 *  addresses move to the English page (docs/site-decisions.md, "Seventeen languages"). */
export const removedLocales = ["hi", "bn", "id", "ur", "mr", "te", "ta", "gu", "kn", "fa", "sw", "fil", "ha", "tl", "in"];
