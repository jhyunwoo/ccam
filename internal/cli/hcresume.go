package cli

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// herdr-core restores a lost terminal from a record a program writes to its
// terminal (OSC 7577) and signs with the terminal's OSC7577_TOKEN. Its parser
// is crates/herdr-core/src/resume/protocol.rs; these are its limits.
const (
	hcMaxElements = 64
	hcMaxFrame    = 8 * 1024
)

// resumeFrame is the OSC 7577 record that tells herdr-core, for the process
// pid, the argv (and the directory cwd, when it is absolute) that restores it:
//
//	ESC ] 7577 ; pid=<pid>:time=<unix s>:argv=<b64>,<b64>...[:cwd=<b64>]:mac=<hex> ESC \
//
// where mac is the SHA-256 of "<body>:<token>". It says no for an empty token,
// a pid below 1, and anything herdr-core would drop the whole record for: no
// element or more than 64, a control character or invalid UTF-8 in an element
// or the cwd, a program (argv[0]) that is neither absolute nor a bare name,
// and a record over 8 KiB. A relative cwd is left out.
func resumeFrame(token string, pid int, at time.Time, argv []string, cwd string) (string, bool) {
	if token == "" || pid <= 0 || len(argv) < 1 || len(argv) > hcMaxElements || !hcProgram(argv[0]) {
		return "", false
	}
	var body strings.Builder
	body.WriteString("pid=" + strconv.Itoa(pid) + ":time=" + strconv.FormatInt(at.Unix(), 10) + ":argv=")
	for i, a := range argv {
		if !hcText(a) {
			return "", false
		}
		if i > 0 {
			body.WriteByte(',')
		}
		body.WriteString(base64.StdEncoding.EncodeToString([]byte(a)))
	}
	if filepath.IsAbs(cwd) {
		if !hcText(cwd) {
			return "", false
		}
		body.WriteString(":cwd=" + base64.StdEncoding.EncodeToString([]byte(cwd)))
	}
	sum := sha256.Sum256([]byte(body.String() + ":" + token))
	frame := "\x1b]7577;" + body.String() + ":mac=" + hex.EncodeToString(sum[:]) + "\x1b\\"
	return frame, len(frame) <= hcMaxFrame
}

// hcText reports whether s is text herdr-core takes in a record: valid UTF-8
// with no control character (below 0x20, 0x7f, or a C1 control).
func hcText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}

// hcProgram reports whether p may start an argv: an absolute path, or a bare
// name (not a flag, with no directory in it).
func hcProgram(p string) bool {
	if filepath.IsAbs(p) {
		return true
	}
	return p != "" && p != "." && p != ".." && !strings.HasPrefix(p, "-") && !strings.Contains(p, "/")
}
