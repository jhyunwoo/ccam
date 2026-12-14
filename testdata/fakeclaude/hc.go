package main

import (
	"os"
	"strconv"
	"strings"
)

// fakeHerdrCore is this program run by the name herdr-core or hc, the program
// the ccam-herdr hook calls inside the Herdr app: it appends its arguments (NUL
// separated, one line per call) to FAKE_HC_LOG, and ends with FAKE_HC_EXIT
// (default 0).
func fakeHerdrCore() {
	if path := os.Getenv("FAKE_HC_LOG"); path != "" {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		must(err)
		// One write, so that calls at the same time do not mix their lines.
		_, err = f.WriteString(strings.Join(os.Args[1:], "\x00") + "\n")
		must(err)
		f.Close()
	}
	code, _ := strconv.Atoi(os.Getenv("FAKE_HC_EXIT"))
	os.Exit(code)
}
