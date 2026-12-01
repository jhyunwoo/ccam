// Package signin parses the output of `claude mcp list` and `claude mcp login`.
package signin

import (
	"regexp"
	"strings"
	"sync"

	"github.com/charmbracelet/x/ansi"
)

const needsAuthSuffix = " - ! Needs authentication"

// osc8 matches an OSC 8 hyperlink opener, ended by BEL or ST, and captures
// its target. It is compiled when first used, not at every ccam start.
var osc8 = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`\x1b\]8;[^;\x07\x1b]*;([^\x07\x1b]*)(?:\x07|\x1b\\)`)
})

// NeedsAuth returns the names of the servers `claude mcp list` reports as
// needing authentication, in output order.
func NeedsAuth(out []byte) []string {
	var names []string
	for _, line := range strings.Split(strings.ReplaceAll(string(out), "\r", ""), "\n") {
		if !strings.HasSuffix(line, needsAuthSuffix) {
			continue
		}
		if name, _, ok := strings.Cut(line, ": "); ok {
			names = append(names, name)
		}
	}
	return names
}

// AuthURL returns the first authorization URL in `claude mcp login` output,
// or "" when there is none.
func AuthURL(out []byte) string {
	for _, m := range osc8().FindAllSubmatch(out, -1) {
		if u := string(m[1]); strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
			return u
		}
	}
	for _, tok := range strings.Fields(ansi.Strip(string(out))) {
		if strings.HasPrefix(tok, "http://") || strings.HasPrefix(tok, "https://") {
			return tok
		}
	}
	return ""
}

// TimedOut reports whether the login ended because authorization timed out.
func TimedOut(out []byte) bool {
	return strings.Contains(string(out), "Authentication timeout")
}

// IsConnector reports whether the login output says the server is a claude.ai connector.
func IsConnector(out []byte) bool {
	return strings.Contains(string(out), "Once authorized on claude.ai")
}

// IsConnectorName reports whether a server name from `claude mcp list` is a claude.ai connector.
func IsConnectorName(server string) bool {
	return strings.HasPrefix(server, "claude.ai ")
}

// ErrorLine returns the most useful line of failed output without escapes:
// the "Couldn't complete authentication" line if present, else the last non-empty line.
func ErrorLine(out []byte) string {
	last := ""
	for _, line := range strings.Split(ansi.Strip(strings.ReplaceAll(string(out), "\r", "")), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "Couldn't complete authentication") {
			return line
		}
		last = line
	}
	return last
}
