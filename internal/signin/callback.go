package signin

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CallbackURL recognises the address Claude Code's sign-in redirects to:
// http://localhost:<port>/callback?code=…&state=… (also 127.0.0.1 or [::1],
// with or without http://). Nothing else is ever requested, so a pasted line
// cannot make ccam contact another host.
func CallbackURL(line string) (*url.URL, bool) {
	s := strings.TrimSpace(line)
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "http" || u.Port() == "" || u.Path != "/callback" || u.User != nil {
		return nil, false
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
	default:
		return nil, false
	}
	q := u.Query()
	if q.Get("code") == "" || q.Get("state") == "" {
		return nil, false
	}
	return u, true
}

// Deliver requests the callback address the way the browser would
// have. Claude Code answers with a redirect to a "signed in" page, which is
// not followed.
func Deliver(u *url.URL) error {
	client := &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Get(u.String())
	if err != nil {
		// A url.Error quotes the address, and with it the sign-in code.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("%v (is the login still waiting? Start it again if it ended)", err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("the sign-in was answered with HTTP %d; the code may have expired, so start the login again", resp.StatusCode)
	}
	return nil
}

// MatchesLink reports whether cb answers the sign-in that authURL started: the
// callback's port is the port of authURL's redirect_uri and its state is
// authURL's state. A link that was renewed carries a new state, and another
// sign-in listens on another port, so neither matches.
func MatchesLink(cb *url.URL, authURL string) bool {
	u, err := url.Parse(authURL)
	if err != nil {
		return false
	}
	q := u.Query()
	redirect, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || redirect.Port() == "" || q.Get("state") == "" {
		return false
	}
	return redirect.Port() == cb.Port() && q.Get("state") == cb.Query().Get("state")
}
