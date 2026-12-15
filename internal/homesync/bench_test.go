package homesync

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// BenchmarkRead reads a ~/.claude with 20,000 files ccam saw before, as the
// dashboard does each time it opens: a marketplace checkout and plugin
// caches several folders deep.
func BenchmarkRead(b *testing.B) {
	home := b.TempDir()
	for i := range 20000 {
		dir := filepath.Join(home, ".claude", "plugins", "marketplaces", "m", fmt.Sprintf("d%d", i%40), fmt.Sprintf("e%d", i%7), ".git", "objects")
		if i%2 == 0 {
			dir = filepath.Join(home, ".claude", "plugins", "cache", "m", fmt.Sprintf("p%d", i%30), "1.0.0", "skills", fmt.Sprintf("s%d", i%9))
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%d", i)), []byte("x"), 0o600); err != nil {
			b.Fatal(err)
		}
	}
	src, err := Read(home, nil)
	if err != nil || len(src.Files) != 20000 {
		b.Fatalf("%v %d", err, len(src.Files))
	}
	last := &Seen{Files: src.Files}
	b.ResetTimer()
	for b.Loop() {
		if _, err := Read(home, last); err != nil {
			b.Fatal(err)
		}
	}
}
