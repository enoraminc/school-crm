// Package demo has the sign-in without a password and the invented school
// that the demo build shows.
//
// Only a build with the tag "demo" contains this package. A normal build
// leaves it out, so no setting can turn it on there.
package demo

import (
	"crypto/rand"
	"encoding/json"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/enoraminc/school-crm/internal/httpapi"
	"github.com/enoraminc/school-crm/internal/school"
)

const (
	cookieName  = "school_crm_demo"
	sessionLife = 8 * time.Hour
	maxSessions = 1000
	signOutPath = "/api/demo/sign-out"
)

// Accounts are the people that a visitor can sign in as.
var Accounts = []school.Caller{
	{ID: "usr_admin", Name: "Morgan Vale", Role: school.RoleAdmin},
	{ID: "usr_office", Name: "Robin Thorne", Role: school.RoleOffice},
	{ID: "usr_amara", Name: "Amara Osei", Role: school.RoleTeacher, TeacherID: "tch_amara"},
	{ID: "usr_jonas", Name: "Jonas Keller", Role: school.RoleTeacher, TeacherID: "tch_jonas"},
}

type session struct {
	caller  school.Caller
	expires time.Time
}

// SignIn lets anybody on this computer choose an account.
type SignIn struct {
	mu       sync.Mutex
	sessions map[string]session
	now      func() time.Time
}

// NewSignIn returns a SignIn with no sessions.
func NewSignIn() *SignIn {
	return &SignIn{sessions: map[string]session{}, now: time.Now}
}

// Authenticate reads the session cookie.
func (s *SignIn) Authenticate(req *http.Request) (school.Caller, bool) {
	cookie, err := req.Cookie(cookieName)
	if err != nil {
		return school.Caller{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.sessions[cookie.Value]
	if !ok || !s.now().Before(found.expires) {
		delete(s.sessions, cookie.Value)
		return school.Caller{}, false
	}
	return found.caller, true
}

// Screen says on every page that this is the demo.
func (s *SignIn) Screen() httpapi.Screen {
	return httpapi.Screen{
		Notice:  "Demo. Every record is invented, and nothing is saved.",
		SignOut: signOutPath,
	}
}

// Routes adds the demo sign-in to the server.
func (s *SignIn) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/demo/accounts", func(w http.ResponseWriter, _ *http.Request) {
		httpapi.WriteJSON(w, http.StatusOK, Accounts)
	})
	mux.HandleFunc("POST /api/demo/sign-in", s.signIn)
	mux.HandleFunc("POST "+signOutPath, s.signOut)
}

func (s *SignIn) signIn(w http.ResponseWriter, req *http.Request) {
	var in struct{ Account string }
	if err := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1<<10)).Decode(&in); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "the request is not valid")
		return
	}
	for _, account := range Accounts {
		if account.ID == in.Account {
			http.SetCookie(w, cookie(s.start(account), int(sessionLife.Seconds())))
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	httpapi.WriteError(w, http.StatusBadRequest, "there is no such demo account")
}

func (s *SignIn) start(caller school.Caller) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.sessions) >= maxSessions {
		clear(s.sessions)
	}
	id := rand.Text()
	s.sessions[id] = session{caller: caller, expires: s.now().Add(sessionLife)}
	return id
}

func (s *SignIn) signOut(w http.ResponseWriter, req *http.Request) {
	if c, err := req.Cookie(cookieName); err == nil {
		s.mu.Lock()
		delete(s.sessions, c.Value)
		s.mu.Unlock()
	}
	http.SetCookie(w, cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

// cookie has no Secure flag because the demo runs on http://localhost only.
func cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteStrictMode,
	}
}

// ThisComputerOnly refuses a request that does not name this computer, so a
// website cannot reach the demo through a name that points at 127.0.0.1.
func ThisComputerOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if !IsLoopback(req.Host) {
			httpapi.WriteError(w, http.StatusForbidden, "the demo answers on this computer only")
			return
		}
		next.ServeHTTP(w, req)
	})
}

// IsLoopback reports whether a host, with or without a port, is this computer.
func IsLoopback(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	if len(host) > 2 && host[0] == '[' && host[len(host)-1] == ']' {
		host = host[1 : len(host)-1]
	}
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}
