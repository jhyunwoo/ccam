package signin

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCallbackURLAccepts(t *testing.T) {
	for _, s := range []string{
		"http://localhost:34841/callback?code=abc&state=xyz\n",
		"  localhost:34841/callback?code=abc&state=xyz  ",
		"http://127.0.0.1:5000/callback?state=xyz&code=abc",
		"http://[::1]:5000/callback?code=abc&state=xyz",
	} {
		if _, ok := CallbackURL(s); !ok {
			t.Errorf("not recognised: %q", s)
		}
	}
}

func TestCallbackURLRejects(t *testing.T) {
	for _, s := range []string{
		"",
		"abc123", // a code for the "Paste code here" prompt
		"http://localhost/callback?code=a&state=b", // no port
		"http://example.com:80/callback?code=a&state=b",
		"http://localhost.example.com:80/callback?code=a&state=b",
		"https://localhost:443/callback?code=a&state=b",
		"http://localhost:1/other?code=a&state=b",
		"http://localhost:1/callback?code=a",
		"http://user@localhost:1/callback?code=a&state=b",
		"file://localhost:1/callback?code=a&state=b",
	} {
		if _, ok := CallbackURL(s); ok {
			t.Errorf("accepted: %q", s)
		}
	}
}

func TestDeliverRequestsTheCallbackWithoutFollowingRedirects(t *testing.T) {
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		http.Redirect(w, r, "https://example.com/signed-in", http.StatusFound)
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL + "/callback?code=c1&state=s1")
	if err := Deliver(u); err != nil {
		t.Fatal(err)
	}
	if got.Get("code") != "c1" || got.Get("state") != "s1" {
		t.Fatalf("callback got %v", got)
	}
}

func TestDeliverReportsHTTPErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad state", http.StatusBadRequest)
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL + "/callback?code=c&state=s")
	if err := Deliver(u); err == nil || !strings.Contains(err.Error(), "HTTP 400") {
		t.Fatalf("err %v", err)
	}
}

func TestMatchesLink(t *testing.T) {
	link := "https://a/authorize?redirect_uri=http%3A%2F%2Flocalhost%3A59860%2Fcallback&state=S1"
	for _, c := range []struct {
		name, cb, link string
		want           bool
	}{
		{"same sign-in", "http://localhost:59860/callback?code=c&state=S1", link, true},
		{"another sign-in's port", "http://localhost:59861/callback?code=c&state=S1", link, false},
		{"the link before renewal", "http://localhost:59860/callback?code=c&state=S0", link, false},
		{"no redirect_uri", "http://localhost:59860/callback?code=c&state=S1", "https://a/authorize?state=S1", false},
		{"no state in link", "http://localhost:59860/callback?code=c&state=S1", "https://a/authorize?redirect_uri=http%3A%2F%2Flocalhost%3A59860%2Fcallback", false},
		{"unparsable link", "http://localhost:59860/callback?code=c&state=S1", "://bad", false},
	} {
		cb, ok := CallbackURL(c.cb)
		if !ok {
			t.Fatalf("%s: callback not recognised", c.name)
		}
		if got := MatchesLink(cb, c.link); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
