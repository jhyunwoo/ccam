package tui

import (
	"slices"
	"unicode/utf8"
)

// otherLayouts holds what the q, r, j and k keys type on common non-Latin
// keyboard layouts, so quit, refresh and move work without switching to
// English. It comes from xkeyboard-config, except Korean 2-set and Zhuyin
// (input methods there) and Japanese kana (hiragana, as an input method
// types it). Layouts are in order of use, and a layout's letter is left out
// (0) where a layout above uses it for another of these keys or, for q, has
// it on any other key. The runes are code points because the source holds
// no Hangul.
var otherLayouts = [...][4]rune{
	{0x3142, 0x3131, 0x3153, 0x314F}, // Korean 2-set
	{0x0439, 0x043A, 0x043E, 0x043B}, // Russian, Ukrainian, Belarusian, Kazakh
	{0x0636, 0x0642, 0x062A, 0x0646}, // Arabic, Persian
	{0x094C, 0x0940, 0x0930, 0x0915}, // Hindi, Marathi InScript
	{0x09CC, 0x09C0, 0x09B0, 0x0995}, // Bengali InScript
	{0x0BCC, 0x0BC0, 0x0BB0, 0x0B95}, // Tamil InScript
	{0x0C4C, 0x0C40, 0x0C30, 0x0C15}, // Telugu InScript
	{0x0ACC, 0x0AC0, 0x0AB0, 0x0A95}, // Gujarati InScript
	{0x0CCC, 0x0CC0, 0x0CB0, 0x0C95}, // Kannada InScript
	{0x0D4C, 0x0D40, 0x0D30, 0x0D15}, // Malayalam InScript
	{0x0A4C, 0x0A40, 0x0A30, 0x0A15}, // Gurmukhi InScript
	{0x0B4C, 0x0B40, 0x0B30, 0x0B15}, // Odia InScript
	{0x0E46, 0x0E1E, 0x0E48, 0x0E32}, // Thai Kedmanee
	{0x305F, 0x3059, 0x307E, 0x306E}, // Japanese kana
	{0x3106, 0x3110, 0x3128, 0x311C}, // Zhuyin
	{0, 0x03C1, 0x03BE, 0x03BA},      // Greek (q types ;)
	{0, 0x05E8, 0x05D7, 0x05DC},      // Hebrew (q types /)
	{0x10E5, 0x10E0, 0x10EF, 0x10D9}, // Georgian
	{0x0573, 0x057D, 0x056B, 0x057F}, // Armenian
	{0, 0x0631, 0x062C, 0x06A9},      // Urdu phonetic
	{0, 0x062F, 0x0627, 0x06A9},      // Urdu NLA
	{0, 0x0438, 0x0442, 0x043D},      // Bulgarian BDS (q types ,)
	{0x0459, 0x0440, 0x0458, 0},      // Serbian, Macedonian
	{0, 0x09AA, 0, 0x09A4},           // Bangla (Bangladesh)
	{0x0573, 0x0580, 0x0575, 0x056F}, // Armenian phonetic
}

// latinKey returns "q", "r", "j" or "k" when s is what that key types on
// one of otherLayouts, and s otherwise.
func latinKey(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n != len(s) || r < utf8.RuneSelf {
		return s
	}
	for _, l := range otherLayouts {
		if i := slices.Index(l[:], r); i >= 0 {
			return "qrjk"[i : i+1]
		}
	}
	return s
}
