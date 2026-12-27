package transcript

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

// RowKind is what a Row of a conversation is.
type RowKind int

const (
	// Prompt is a prompt a person sent (entry.prompt); Marked says that its
	// text starts with one of the marks given to Rows.
	Prompt RowKind = iota
	// Reply is one API response, with the token counts of its request. Claude
	// Code writes a row for each content block of a response, and a resumed or
	// forked conversation copies rows: they repeat MessageID.
	Reply
	// Owner is a session-owner row: the Claude account and organization the
	// session started as. Claude Code (2.1.346-2.1.358) writes the same one
	// again after another account resumes the session under its id.
	Owner
)

// Row is what a token count reads of one row of a conversation: numbers,
// ids and the folder, never the text of a prompt or a reply.
type Row struct {
	Kind RowKind
	At   time.Time // zero on an Owner row, which has no time
	Cwd  string    // the folder the session was in

	// Prompt
	Marked bool

	// Reply
	MessageID  string
	Model      string
	Input      int64 // not from the prompt cache
	CacheRead  int64
	CacheWrite int64
	Output     int64

	// Owner
	Account string // accountUuid
	Org     string // organizationUuid
}

// rowMarks are what a line holds when it may be a Row; most lines hold none
// and are not parsed.
var rowMarks = [][]byte{[]byte(`"output_tokens"`), []byte(`"user"`), []byte(`"session-owner"`)}

// Rows calls fn for each prompt a person sent, each reply with token counts
// and each session-owner row of the conversation at path, in the file's
// order. The file is read line by line, never as a whole. A prompt whose
// text starts with one of marks is Marked; the text itself is not kept.
//
// The rows are as Claude Code 2.1.331-2.1.358 writes them: an assistant row
// has message.id, message.model and message.usage (input_tokens,
// cache_read_input_tokens, cache_creation_input_tokens, output_tokens), and a
// session-owner row has accountUuid and organizationUuid. A reply Claude Code
// made itself (model "<synthetic>") is no request and is left out.
func Rows(path string, marks []string, fn func(Row)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<16)
	var long []byte // a line longer than the reader's buffer
	for {
		line, err := r.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			long = append(long, line...)
			continue
		}
		if len(long) > 0 {
			line = append(long, line...)
			long = long[:0]
		}
		if row, ok := parseRow(line, marks); ok {
			fn(row)
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// parseRow reads line as a Row; ok is false for every other line, a half
// written one included.
func parseRow(line []byte, marks []string) (Row, bool) {
	marked := false
	for _, m := range rowMarks {
		marked = marked || bytes.Contains(line, m)
	}
	// A tool's result is no prompt, and the longest rows are such results.
	// (In a text the key's quotes would be escaped.)
	if !marked || bytes.Contains(line, []byte(`"toolUseResult":`)) {
		return Row{}, false
	}
	var e struct {
		entry
		At      time.Time `json:"timestamp"`
		Cwd     string    `json:"cwd"`
		Account string    `json:"accountUuid"`
		Org     string    `json:"organizationUuid"`
		Message struct {
			ID      string          `json:"id"`
			Model   string          `json:"model"`
			Content json.RawMessage `json:"content"`
			Usage   *struct {
				Input      *int64 `json:"input_tokens"`
				CacheRead  *int64 `json:"cache_read_input_tokens"`
				CacheWrite *int64 `json:"cache_creation_input_tokens"`
				Output     *int64 `json:"output_tokens"`
			} `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &e) != nil {
		return Row{}, false
	}
	switch e.Type {
	case "session-owner":
		return Row{Kind: Owner, Account: e.Account, Org: e.Org}, e.Account != ""
	case "user":
		e.entry.Message.Content = e.Message.Content
		text, ok := e.prompt()
		row := Row{Kind: Prompt, At: e.At, Cwd: e.Cwd}
		for _, m := range marks {
			row.Marked = row.Marked || strings.HasPrefix(text, m)
		}
		return row, ok && !e.At.IsZero()
	case "assistant":
		u := e.Message.Usage
		if u == nil || e.Message.Model == "" || e.Message.Model == synthetic || e.At.IsZero() {
			return Row{}, false
		}
		row := Row{Kind: Reply, At: e.At, Cwd: e.Cwd, MessageID: e.Message.ID, Model: e.Message.Model}
		for _, c := range []struct {
			to   *int64
			from *int64
		}{{&row.Input, u.Input}, {&row.CacheRead, u.CacheRead}, {&row.CacheWrite, u.CacheWrite}, {&row.Output, u.Output}} {
			if c.from == nil {
				continue // a missing count is zero
			}
			if *c.from < 0 {
				return Row{}, false
			}
			*c.to = *c.from
		}
		return row, true
	}
	return Row{}, false
}
