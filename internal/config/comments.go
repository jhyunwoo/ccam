package config

import (
	"bytes"
	"reflect"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

// keepComments carries the comments of old, the file a save replaces, into
// out, what it writes now. A comment line above a key or table goes above
// the same key or table in out, one after a value after the same value, and
// lines right below a key with a blank line after them (a commented-out
// setting, say) below the same key; those above the first and after the
// last key or table stay at the top and the end. An account, group or
// folder rule is known by its name (or path), so its comments follow it,
// through a rename too (renamed maps the names of old's accounts and groups
// to the ones they have in out), and go when it goes. Comments inside a
// value (a multi-line array) are lost. When old does not parse, or what
// comes out does not read back as out does, out is returned as it is.
func keepComments(old, out []byte, renamed map[entry]string) []byte {
	was, tail, ok := scanTOML(old, renamed)
	if !ok || len(was) == 0 && len(tail.above) == 0 {
		return out
	}
	now, _, ok := scanTOML(out, nil)
	if !ok {
		return out
	}
	byID := map[string]tomlExpr{}
	head := tomlExpr{}
	if len(was) == 0 {
		// Comments only: they stay at the top.
		head.above, head.gap, tail = tail.above, true, tomlExpr{}
	} else {
		for _, x := range was {
			byID[x.id] = x
		}
		// The comments above the first key or table, up to the last blank
		// line among them, are the file's own; the rest are the first key's.
		first := was[0]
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
	}

	starts, ends := map[int]string{}, map[int]string{}
	for _, x := range now {
		starts[x.first], ends[x.last] = x.id, x.id
	}
	var b strings.Builder
	writeComments(&b, head.above, head.gap)
	for i, line := range strings.SplitAfter(string(out), "\n") {
		if id, ok := starts[i]; ok {
			writeComments(&b, byID[id].above, byID[id].gap)
		}
		id, end := ends[i]
		if end && byID[id].trailing != "" {
			body, nl := strings.CutSuffix(line, "\n")
			line = body + " " + byID[id].trailing
			if nl {
				line += "\n"
			}
		}
		b.WriteString(line)
		if end {
			writeComments(&b, byID[id].below, false)
		}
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
	gap         bool     // a blank line between its comments and it
	trailing    string   // the comment after it on its last line
	below       []string // comment lines right below it, a blank line after them
}

type tomlComment struct {
	text string
	line int
}

// scanTOML lists the keys and table headers of data in order, each with
// its comments, and the comment lines after the last one (tail.above;
// tail.gap: a blank line before them). An account or group named in
// renamed is known by the name it maps to.
func scanTOML(data []byte, renamed map[entry]string) (xs []tomlExpr, tail tomlExpr, ok bool) {
	lineOf := func(offset uint32) int { return bytes.Count(data[:offset], []byte("\n")) }
	var pending []tomlComment
	// settle gives the comments read since the last key or table: those
	// right below it that a blank line ends (or the end of the file, when
	// next is -1) are its own; the rest go above what starts on line next.
	settle := func(next int) (above []string, gap bool) {
		if len(xs) > 0 && len(pending) > 0 && pending[0].line == xs[len(xs)-1].last+1 {
			run := 1
			for run < len(pending) && pending[run].line == pending[run-1].line+1 {
				run++
			}
			if run < len(pending) || next < 0 || next > pending[run-1].line+1 {
				for _, c := range pending[:run] {
					xs[len(xs)-1].below = append(xs[len(xs)-1].below, c.text)
				}
				pending = pending[run:]
			}
		}
		for i, c := range pending {
			if i > 0 && c.line > pending[i-1].line+1 {
				above = append(above, "")
			}
			above = append(above, c.text)
		}
		if len(pending) > 0 {
			last := pending[len(pending)-1].line
			gap = next < 0 && pending[0].line > xs[len(xs)-1].last+1 || next > last+1
		}
		pending = nil
		return above, gap
	}
	p := unstable.Parser{KeepComments: true}
	p.Reset(data)
	for p.NextExpression() {
		e := p.Expression()
		if e.Kind == unstable.Comment {
			pending = append(pending, tomlComment{string(e.Data), lineOf(e.Raw.Offset)})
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
		x.above, x.gap = settle(x.first)
		xs = append(xs, x)
	}
	if p.Error() != nil {
		return nil, tomlExpr{}, false
	}
	if len(xs) == 0 {
		for _, c := range pending {
			tail.above = append(tail.above, c.text)
		}
	} else {
		tail.above, tail.gap = settle(-1)
	}
	nameTOML(xs, renamed)
	return xs, tail, true
}

// nameTOML sets the id of each of xs. An element of an array of tables
// ([[profile]]) is known by its name or path key, else by its place; a
// second element with the same name by that and its place among them. A
// name in renamed counts as the one it maps to.
func nameTOML(xs []tomlExpr, renamed map[entry]string) {
	table, array, element := "", "", ""
	seen := map[string]int{}
	for i := range xs {
		x := &xs[i]
		path := strings.Join(x.keys, ".")
		switch x.kind {
		case unstable.ArrayTable:
			element = path + "[]"
			for _, k := range xs[i+1:] {
				if k.kind != unstable.KeyValue {
					break
				}
				if key := strings.Join(k.keys, "."); (key == "name" || key == "path") && k.str != "" {
					v := k.str
					if to, ok := renamed[entry{path, v}]; ok && key == "name" {
						v = to
					}
					element = path + "[" + key + "=" + v + "]"
					break
				}
			}
			seen[element]++
			if n := seen[element]; n > 1 || strings.HasSuffix(element, "[]") {
				element += "#" + strconv.Itoa(n)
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
