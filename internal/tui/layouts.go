package tui

import (
	"slices"
	"unicode/utf8"
)

// latinKeys are the keys of a US layout that koreanJamo covers: every
// letter, and the letters whose shift types another jamo on the Korean
// layout (shift types the same jamo on the other keys).
const latinKeys = "qwertyuiopasdfghjklzxcvbnmQWERTOP"

// koreanJamo is what the keys of latinKeys type on the Korean 2-set layout,
// so key commands work without switching to English. The jamo are code
// points because the source holds no Hangul.
var koreanJamo = [len(latinKeys)]rune{
	0x3142, 0x3148, 0x3137, 0x3131, 0x3145, 0x315B, 0x3155, 0x3151, 0x3150, 0x3154,
	0x3141, 0x3134, 0x3147, 0x3139, 0x314E, 0x3157, 0x3153, 0x314F, 0x3163,
	0x314B, 0x314C, 0x314A, 0x314D, 0x3160, 0x315C, 0x3161,
	0x3143, 0x3149, 0x3138, 0x3132, 0x3146, 0x3152, 0x3156,
}

// latinKey returns the key of latinKeys that s is typed with on the Korean
// layout, and s otherwise.
func latinKey(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n != len(s) {
		return s
	}
	if i := slices.Index(koreanJamo[:], r); i >= 0 {
		return latinKeys[i : i+1]
	}
	return s
}
