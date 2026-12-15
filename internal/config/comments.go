package config

import (
	"bytes"
	"reflect"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

// keepComments carries the comments of old, the file a save replaces, into
// out, what it writes now. A comment line above a key or table goes above
// the same key or table in out, and one after a value after the same value;
// those above the first and after the last key or table stay at the top and
// the end. An account, group or folder rule is known by its name (or path),
// so its comments follow it, and go when it goes. Comments inside a value
// (a multi-line array) are lost. When old does not parse, or what comes out
// does not read back as out does, out is returned as it is.
func keepComments(old, out []byte) []byte {
	was, tail, ok := scanTOML(old)
	if !ok || len(was) == 0 {
		return out
	}
	now, _, ok := scanTOML(out)
	if !ok || len(now) == 0 {
		return out
	}
	byID := map[string]tomlExpr{}
	for _, x := range was[1:] {
		if _, dup := byID[x.id]; !dup {
			byID[x.id] = x
		}
	}
	// The comments above the first key or table, up to the last blank line
	// among them, are the file's own; the rest are the first key's.
	first, head := was[0], tomlExpr{}
	blank := -1
	for i, l := range first.above {
		if l == "" {
			blank = i
		}
	}
	switch {
	case blank >= 0:
		head.above, head.gap = first.above[:blank], true
		first.above = first.above[blank+1:]
	case first.gap:
		head.above, head.gap = first.above, true
		first.above, first.gap = nil, false
	}
	byID[first.id] = first

	starts, ends := map[int]string{}, map[int]string{}
	for _, x := range now {
		starts[x.first], ends[x.last] = x.id, x.id
	}
	var b strings.Builder
	writeComments(&b, head.above, head.gap)
	lines := strings.SplitAfter(string(out), "\n")
	for i, line := range lines {
		if id, ok := starts[i]; ok {
			if x, ok := byID[id]; ok {
				writeComments(&b, x.above, x.gap)
			}
		}
		if id, ok := ends[i]; ok && byID[id].trailing != "" {
			body, nl := strings.CutSuffix(line, "\n")
			line = body + " " + byID[id].trailing
			if nl {
				line += "\n"
			}
		}
		b.WriteString(line)
	}
	if len(tail.above) > 0 {
		if tail.gap {
			b.WriteString("\n")
		}
		writeComments(&b, tail.above, false)
	}
	var got, want map[string]any
	if toml.Unmarshal([]byte(b.String()), &got) != nil || toml.Unmarshal(out, &want) != nil || !reflect.DeepEqual(got, want) {
		return out
	}
	return []byte(b.String())
}

// writeComments writes comment lines ("" for a blank line between them),
// then a blank line when gap is set.
func writeComments(b *strings.Builder, lines []string, gap bool) {
	for _, l := range lines {
		b.WriteString(l)
		b.WriteString("\n")
	}
	if gap && len(lines) > 0 {
		b.WriteString("\n")
	}
}

// tomlExpr is a key or a table header of a TOML document.
type tomlExpr struct {
	kind        unstable.Kind
	keys        []string
	str         string // a key's value, when that is a string
	id          string // what it is, wherever it moves in the document
	first, last int    // the lines it starts and ends on, from 0
	above       []string
	gap         bool   // a blank line between its comments and it
	trailing    string // the comment after it on its last line
}

// scanTOML lists the keys and table headers of data in order, each with
// the comment lines just above it, and the comment lines after the last
// one (tail.above; tail.gap: a blank line before them).
func scanTOML(data []byte) (xs []tomlExpr, tail tomlExpr, ok bool) {
	lineOf := func(offset uint32) int { return bytes.Count(data[:offset], []byte("\n")) }
	var above []string
	prev := -1 // the line of the last thing read
	p := unstable.Parser{KeepComments: true}
	p.Reset(data)
	for p.NextExpression() {
		e := p.Expression()
		if e.Kind == unstable.Comment {
			line := lineOf(e.Raw.Offset)
			if len(above) > 0 && line > prev+1 {
				above = append(above, "")
			}
			if len(above) == 0 {
				tail.gap = line > prev+1 && prev >= 0
			}
			above = append(above, string(e.Data))
			prev = line
			continue
		}
		x := tomlExpr{kind: e.Kind}
		for it := e.Key(); it.Next(); {
			k := it.Node()
			if len(x.keys) == 0 {
				x.first = lineOf(k.Raw.Offset)
			}
			x.keys = append(x.keys, string(k.Data))
		}
		x.last = x.first
		if e.Kind == unstable.KeyValue {
			x.first, x.last = lineOf(e.Raw.Offset), lineOf(e.Raw.Offset+e.Raw.Length)
			if v := e.Value(); v.Kind == unstable.String {
				x.str = string(v.Data)
			}
		}
		if n := e.Next(); n != nil && n.Kind == unstable.Comment {
			x.trailing = string(n.Data)
		}
		x.above, x.gap = above, len(above) > 0 && x.first > prev+1
		above, prev = nil, x.last
		xs = append(xs, x)
	}
	if p.Error() != nil {
		return nil, tomlExpr{}, false
	}
	tail.above = above
	nameTOML(xs)
	return xs, tail, true
}

// nameTOML sets the id of each of xs. An element of an array of tables
// ([[profile]]) is known by its name or path key, else by its place.
func nameTOML(xs []tomlExpr) {
	table, array, element := "", "", ""
	count := map[string]int{}
	for i := range xs {
		x := &xs[i]
		path := strings.Join(x.keys, ".")
		switch x.kind {
		case unstable.ArrayTable:
			count[path]++
			element = path + "[#" + strings.Repeat("|", count[path]) + "]"
			for _, k := range xs[i+1:] {
				if k.kind != unstable.KeyValue {
					break
				}
				if key := strings.Join(k.keys, "."); (key == "name" || key == "path") && k.str != "" {
					element = path + "[" + key + "=" + k.str + "]"
					break
				}
			}
			array, table = path, element
			x.id = "[[" + table + "]]"
		case unstable.Table:
			table = path
			if array != "" && strings.HasPrefix(path, array+".") {
				table = element + path[len(array):]
			}
			x.id = "[" + table + "]"
		default:
			x.id = table + "." + path
		}
	}
}
