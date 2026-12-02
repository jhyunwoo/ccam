package clean

import "testing"

func TestTextDropsWhatATerminalWouldAct(t *testing.T) {
	for in, want := range map[string]string{
		"plain name":                 "plain name",
		"café 中文":                    "café 中文",
		"a\x1b[2Jb":                  "a[2Jb",
		"a\x1b]0;title\x07b":         "a]0;titleb",
		"a\u009b31mb":                "a31mb",
		"a\u009d0;t\u009cb":          "a0;tb",
		"line\r\x1b[1Aover":          "line[1Aover",
		"one\ntwo\tthree":            "onetwothree",
		"a\x7fb\x00c":                "abc",
		"user‮gpj.exe":               "usergpj.exe",
		"a⁦b⁩c‏d":                    "abcd",
		"bad \xff utf8 \x1b[31m end": "bad � utf8 [31m end",
	} {
		if got := Text(in); got != want {
			t.Errorf("Text(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLinesKeepsNewlinesAndTabs(t *testing.T) {
	if got, want := Lines("one\n\ttwo\r\x1b[2K\nthree\u009b1A"), "one\n\ttwo[2K\nthree1A"; got != want {
		t.Errorf("Lines = %q, want %q", got, want)
	}
}
