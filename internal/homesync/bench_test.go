package homesync

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

// BenchmarkBuildMarketplaceChange plans one changed file of a marketplace
// of 2,000 files, a quarter of them under .git/, for a group that holds
// all of it as ccam last saw it: the rest of it is checked in the group.
func BenchmarkBuildMarketplaceChange(b *testing.B) {
	root := b.TempDir()
	home, group := filepath.Join(root, "home"), filepath.Join(root, "group")
	content := []byte(strings.Repeat("x", 1024))
	var first string
	for i := range 2000 {
		rel := filepath.Join("plugins", "marketplaces", "m", fmt.Sprintf("d%d", i%20), fmt.Sprintf("f%d.md", i))
		if i%4 == 0 {
			rel = filepath.Join("plugins", "marketplaces", "m", ".git", "objects", fmt.Sprintf("%02x", i%256), fmt.Sprintf("o%d", i))
		}
		if first == "" {
			first = rel
		}
		for _, dir := range []string{filepath.Join(home, ".claude"), group} {
			path := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				b.Fatal(err)
			}
			if err := os.WriteFile(path, content, 0o600); err != nil {
				b.Fatal(err)
			}
		}
	}
	src, err := Read(home, nil)
	if err != nil || len(src.Files) != 2000 {
		b.Fatalf("%v %d", err, len(src.Files))
	}
	last := &Seen{Files: src.Files}
	if err := os.WriteFile(filepath.Join(home, ".claude", first), []byte("changed"), 0o600); err != nil {
		b.Fatal(err)
	}
	if src, err = Read(home, last); err != nil {
		b.Fatal(err)
	}
	targets := []Target{{Name: "group default", Dir: group, Accounts: []string{"a"}, Items: Items}}
	if pl, err := Build(src, last, targets); err != nil || len(pl.Ops) != 1 || pl.Ops[0].Kind != Overwrite {
		b.Fatalf("%v %+v", err, pl)
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := Build(src, last, targets); err != nil {
			b.Fatal(err)
		}
	}
}
