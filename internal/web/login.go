package web

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

// loginTTL is how long the browser has to start and use its login code.
const loginTTL = time.Minute

// login is the one-time code in the address given to the browser's opener.
// Other users can read that address off the opener's command line, so the
// code starts a session of its own rather than being the terminal's token.
// Whoever uses it second ends that session: if someone else got there
// first, the browser's own visit throws them out.
type login struct {
	mu      sync.Mutex
	code    string
	expires time.Time
	used    bool
	session string // the token of the session it started
}

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b) // never fails: it crashes the program instead
	return hex.EncodeToString(b)
}

func same(a, b string) bool {
	return a != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// LoginCode makes the code for /?login=, replacing any earlier one.
func (s *Server) LoginCode() string {
	s.login.mu.Lock()
	defer s.login.mu.Unlock()
	s.login.code, s.login.expires = newToken(), time.Now().Add(loginTTL)
	s.login.used, s.login.session = false, ""
	return s.login.code
}

// redeem swaps a login code for a new session token.
func (l *login) redeem(code string) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !same(code, l.code) {
		return "", false
	}
	if l.used {
		l.session = ""
		return "", false
	}
	if time.Now().After(l.expires) {
		return "", false
	}
	l.used, l.session = true, newToken()
	return l.session, true
}

// usable reports whether redeem would accept the code, without using it.
func (l *login) usable(code string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return same(code, l.code) && !l.used && time.Now().Before(l.expires)
}

// validToken accepts the terminal's token and the browser session's.
func (s *Server) validToken(t string) bool {
	if same(t, s.token) {
		return true
	}
	s.login.mu.Lock()
	defer s.login.mu.Unlock()
	return same(t, s.login.session)
}

// sessionToken is the token in the request's cookie, or "" if there is no
// valid one.
func (s *Server) sessionToken(r *http.Request) string {
	if c, err := r.Cookie(cookieName); err == nil && s.validToken(c.Value) {
		return c.Value
	}
	return ""
}
