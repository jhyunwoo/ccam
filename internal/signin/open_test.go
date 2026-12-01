package signin

import (
	"reflect"
	"runtime"
	"testing"
)

func TestOpenURLCommand(t *testing.T) {
	const u = "https://x"
	env := func(kv ...string) func(string) string {
		return func(k string) string {
			for i := 0; i+1 < len(kv); i += 2 {
				if kv[i] == k {
					return kv[i+1]
				}
			}
			return ""
		}
	}
	have := func(names ...string) func(string) bool {
		return func(n string) bool {
			for _, m := range names {
				if m == n {
					return true
				}
			}
			return false
		}
	}
	cases := []struct {
		name   string
		goos   string
		getenv func(string) string
		wsl    bool
		have   func(string) bool
		want   []string
	}{
		{"BROWSER first", "linux", env("BROWSER", "firefox"), true, have("wslview"), []string{"firefox", u}},
		{"BROWSER on macOS", "darwin", env("BROWSER", "lynx"), false, have(), []string{"lynx", u}},
		{"macOS", "darwin", env(), false, have(), []string{"open", u}},
		{"Windows", "windows", env(), false, have(), []string{"rundll32", "url.dll,FileProtocolHandler", u}},
		{"WSL with wslview", "linux", env(), true, have("wslview"), []string{"wslview", u}},
		{"WSL without wslview", "linux", env(), true, have(), []string{"rundll32.exe", "url.dll,FileProtocolHandler", u}},
		{"Linux", "linux", env(), false, have("wslview"), []string{"xdg-open", u}},
		{"FreeBSD", "freebsd", env(), false, have(), []string{"xdg-open", u}},
	}
	for _, c := range cases {
		if got := openCommand(c.goos, u, c.getenv, c.wsl, c.have); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// The link comes from an MCP server's metadata, and the Windows opener
// opens any scheme: only an http or https link with a host is opened.
// BROWSER is a command that does nothing, so no browser starts.
func TestOpenURLRefusesOtherLinks(t *testing.T) {
	t.Setenv("BROWSER", "true")
	for _, u := range []string{
		"httpx://example.com/", "file:///etc/passwd", "file://host/share", "javascript:alert(1)",
		"https:///no-host", "http:example.com", "", "ms-settings:", "\\\\host\\share",
	} {
		if err := OpenURL(u); err == nil {
			t.Errorf("OpenURL(%q) opened it", u)
		}
	}
	if runtime.GOOS == "windows" {
		return // no true command
	}
	for _, u := range []string{"https://auth.example/authorize?state=s", "HTTP://Example.com:8080/x"} {
		if err := OpenURL(u); err != nil {
			t.Errorf("OpenURL(%q): %v", u, err)
		}
	}
}
