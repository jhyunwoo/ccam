package cli

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jhyunwoo/ccam/internal/signin"
)

type pipe struct {
	bytes.Buffer
	closed bool
}

func (p *pipe) Close() error { p.closed = true; return nil }

func TestRelayLoginDeliversCallbackAndForwardsTheRest(t *testing.T) {
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		http.Redirect(w, r, "https://example.com/signed-in", http.StatusFound) // not followed
	}))
	defer srv.Close()

	in := bufio.NewReader(strings.NewReader("pasted-code\n" + srv.URL + "/callback?code=c1&state=s1\nlast"))
	var toClaude pipe
	var msg bytes.Buffer
	relayLogin(&lineSource{in: in}, nil, &toClaude, &msg, signin.Deliver, nil)

	if got.Get("code") != "c1" || got.Get("state") != "s1" {
		t.Fatalf("callback got %v", got)
	}
	if toClaude.String() != "pasted-code\nlast" || !toClaude.closed {
		t.Fatalf("claude got %q (closed %v)", toClaude.String(), toClaude.closed)
	}
	if !strings.Contains(msg.String(), "Passed the sign-in") {
		t.Fatalf("message %q", msg.String())
	}
}

func TestRelayLoginReportsAFailedDelivery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad state", http.StatusBadRequest)
	}))
	defer srv.Close()
	in := bufio.NewReader(strings.NewReader(srv.URL + "/callback?code=c&state=s\n"))
	var toClaude pipe
	var msg bytes.Buffer
	relayLogin(&lineSource{in: in}, nil, &toClaude, &msg, signin.Deliver, nil)
	if !strings.Contains(msg.String(), "HTTP 400") || toClaude.Len() != 0 {
		t.Fatalf("message %q, claude got %q", msg.String(), toClaude.String())
	}
}

func TestReadLineShowsStars(t *testing.T) {
	in := bufio.NewReader(strings.NewReader("ab\x7fc\x1bd\r\x7fé\n\x04"))
	var stars bytes.Buffer
	for _, want := range []string{"acd\n", "é\n"} {
		if line, err := readLine(in, &stars); line != want || err != nil {
			t.Fatalf("got %q, %v; want %q", line, err, want)
		}
	}
	if line, err := readLine(in, &stars); line != "" || err != io.EOF {
		t.Fatalf("Ctrl-D: got %q, %v", line, err)
	}
	if got := stars.String(); got != "**\b \b**\n*\n" {
		t.Fatalf("stars %q", got)
	}
}
