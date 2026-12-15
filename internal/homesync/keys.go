package homesync

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/jhyunwoo/ccam/internal/profile"
	"github.com/jhyunwoo/ccam/internal/share"
)

const installed = "plugins/installed_plugins.json"

// jsonFiles are merged key by key rather than replaced: the settings files
// by their top-level keys (false) and the plugin registries, which hold
// absolute paths, by plugin or marketplace (true).
var jsonFiles = map[string]bool{
	"settings.json":                   false,
	"keybindings.json":                false,
	installed:                         true,
	"plugins/known_marketplaces.json": true,
}

// placeholder stands for a plugins folder in keySum, so a registry entry
// sums the same in ~/.claude and in every group and account.
const placeholder = "\x00plugins"

// keyed is the object a JSON file is merged by: the plugins of
// installed_plugins.json (made when missing), the whole object of the
// others. ok is false when doc has no such object.
func keyed(rel string, doc any) (map[string]any, bool) {
	m, ok := doc.(map[string]any)
	if !ok || rel != installed {
		return m, ok
	}
	if m["plugins"] == nil {
		m["plugins"] = map[string]any{}
	}
	p, ok := m["plugins"].(map[string]any)
	return p, ok
}

// keySum is the sha256 of one key's value, with the paths under dirs (a
// plugins folder) written the same for every folder.
func keySum(v any, dirs ...string) string {
	b, _ := json.Marshal(v)
	if len(dirs) > 0 {
		var c any
		_ = json.Unmarshal(b, &c)
		sep := string(filepath.Separator)
		c = profile.RewriteStrings(c, func(s string) string {
			for _, d := range dirs {
				if rest, ok := strings.CutPrefix(s, d+sep); ok && d != "" {
					return placeholder + sep + rest
				}
			}
			return s
		})
		b, _ = json.Marshal(c)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// keySums sums each key of a JSON file; nil when it is not a JSON object.
func keySums(rel string, data []byte, dirs ...string) map[string]string {
	var doc any
	if json.Unmarshal(data, &doc) != nil {
		return nil
	}
	m, ok := keyed(rel, doc)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = keySum(v, dirs...)
	}
	return out
}

// mergeInto merges overlay into base as share.MergeJSONBytes does: objects
// merge, arrays join, and base's other values win.
func mergeInto(base, overlay any) any {
	a, _ := json.Marshal(map[string]any{"v": base})
	b, _ := json.Marshal(map[string]any{"v": overlay})
	out, err := share.MergeJSONBytes(a, b)
	if err != nil {
		return base
	}
	var m map[string]any
	if json.Unmarshal(out, &m) != nil {
		return base
	}
	return m["v"]
}
