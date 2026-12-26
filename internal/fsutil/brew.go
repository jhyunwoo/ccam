package fsutil

import (
	"os"
	"path/filepath"
	"strings"
)

// BrewLink is the path at which a program that Homebrew installed stays
// across upgrades: <prefix>/opt/<formula>/… for
// <prefix>/Cellar/<formula>/<version>/…, a folder an upgrade deletes. Any
// other path is returned as it is.
func BrewLink(path string) string {
	prefix, rest, ok := strings.Cut(path, "/Cellar/")
	parts := strings.SplitN(rest, "/", 3)
	if !ok || len(parts) < 3 {
		return path
	}
	link := filepath.Join(prefix, "opt", parts[0], parts[2])
	if _, err := os.Stat(link); err != nil {
		return path
	}
	return link
}
