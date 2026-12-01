package signin

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// OpenURL opens url in the browser. It only starts the opener: nothing
// waits for it, and its output goes nowhere, so it never shows over the
// dashboard. The link comes from an MCP server and the system's opener
// opens any scheme (a file, a program), so only an http or https link with
// a host is opened.
func OpenURL(url string) error {
	if !webLink(url) {
		return fmt.Errorf("not opening %q: only http and https links are opened", url)
	}
	have := func(name string) bool { _, err := exec.LookPath(name); return err == nil }
	argv := openCommand(runtime.GOOS, url, os.Getenv, isWSL(), have)
	c := exec.Command(argv[0], argv[1:]...)
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}

// webLink reports whether s is an http or https URL with a host.
func webLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

// openCommand is the command that opens url: $BROWSER when set, else the
// system's opener. Under WSL that is wslview when have finds it, else the
// Windows one, which WSL runs from Linux.
func openCommand(goos, url string, getenv func(string) string, wsl bool, have func(string) bool) []string {
	switch {
	case getenv("BROWSER") != "":
		return []string{getenv("BROWSER"), url}
	case goos == "darwin":
		return []string{"open", url}
	case goos == "windows":
		return []string{"rundll32", "url.dll,FileProtocolHandler", url}
	case wsl && have("wslview"):
		return []string{"wslview", url}
	case wsl:
		return []string{"rundll32.exe", "url.dll,FileProtocolHandler", url}
	default:
		return []string{"xdg-open", url}
	}
}

// isWSL reports whether this is Linux under WSL, whose kernel names
// Microsoft in its release.
func isWSL() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	return err == nil && strings.Contains(strings.ToLower(string(data)), "microsoft")
}
