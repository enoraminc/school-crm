// Package httpapi serves the school records over HTTP, and the web app that
// uses them.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/enoraminc/school-crm/internal/school"
)

// Authenticator says who sent a request. The server asks it on every
// request, so a sign-in that ends stops working at once.
type Authenticator interface {
	Authenticate(*http.Request) (school.Caller, bool)
	// Screen is asked once, when the server starts.
	Screen() Screen
}

// Screen is what the web app shows about the sign-in in use. Empty fields
// show nothing.
type Screen struct {
	// Notice is a line of text on every page.
	Notice string `json:"notice,omitempty"`
	// SignOut is the address that ends the session when it gets a POST.
	SignOut string `json:"signOut,omitempty"`
}

// Closed is the Authenticator that lets nobody in. A build without a sign-in
// method uses it.
type Closed struct{}

// Authenticate always refuses.
func (Closed) Authenticate(*http.Request) (school.Caller, bool) { return school.Caller{}, false }

// Screen has nothing to show, because nobody gets in.
func (Closed) Screen() Screen { return Screen{} }

// Route is one address of the API that needs a signed-in caller.
type Route struct {
	Method, Path string
	handle       func(school.Caller, *http.Request) (any, error)
}

const maxBody = 64 << 10

// Routes lists every address that serves records. A handler here cannot run
// without a caller, and the access test fails when a route has no row in it.
func Routes(r *school.Records, screen Screen) []Route {
	return []Route{
		{"GET", "/api/session", func(c school.Caller, _ *http.Request) (any, error) {
			return struct {
				User school.Caller       `json:"user"`
				Can  []school.Permission `json:"can"`
				Screen
			}{c, r.Permissions(c), screen}, nil
		}},
		{"GET", "/api/dashboard", func(c school.Caller, _ *http.Request) (any, error) {
			return r.Dashboard(c)
		}},

		{"GET", "/api/students", func(c school.Caller, req *http.Request) (any, error) {
			q := req.URL.Query()
			p, err := paging(req)
			if err != nil {
				return nil, err
			}
			return r.Students(c, school.StudentQuery{
				Paging: p, Text: q.Get("q"), Grade: q.Get("grade"), Status: q.Get("status"), ClassID: q.Get("classId"),
			})
		}},
		{"GET", "/api/students/{id}", func(c school.Caller, req *http.Request) (any, error) {
			return r.Student(c, req.PathValue("id"))
		}},
		{"POST", "/api/students", save(r.SaveStudent)},
		{"PATCH", "/api/students/{id}", save(r.SaveStudent)},
		{"DELETE", "/api/students/{id}", remove(r.DeleteStudent)},

		{"GET", "/api/teachers", list(r.Teachers)},
		{"POST", "/api/teachers", save(r.SaveTeacher)},
		{"PATCH", "/api/teachers/{id}", save(r.SaveTeacher)},
		{"DELETE", "/api/teachers/{id}", remove(r.DeleteTeacher)},

		{"GET", "/api/classes", list(r.Classes)},
		{"POST", "/api/classes", save(r.SaveClass)},
		{"PATCH", "/api/classes/{id}", save(r.SaveClass)},
		{"DELETE", "/api/classes/{id}", remove(r.DeleteClass)},

		{"GET", "/api/leads", func(c school.Caller, _ *http.Request) (any, error) {
			return r.Pipeline(c)
		}},
		{"POST", "/api/leads", save(r.SaveLead)},
		{"PATCH", "/api/leads/{id}", save(r.SaveLead)},
		{"POST", "/api/leads/{id}/stage", func(c school.Caller, req *http.Request) (any, error) {
			var in struct{ Stage, Note string }
			if err := decode(req, &in); err != nil {
				return nil, err
			}
			return r.MoveLead(c, req.PathValue("id"), in.Stage, in.Note)
		}},
		{"DELETE", "/api/leads/{id}", remove(r.DeleteLead)},

		{"GET", "/api/resources", func(c school.Caller, req *http.Request) (any, error) {
			p, err := paging(req)
			if err != nil {
				return nil, err
			}
			return r.Resources(c, req.URL.Query().Get("q"), req.URL.Query().Get("type"), p)
		}},
		{"POST", "/api/resources", save(r.SaveResource)},
		{"PATCH", "/api/resources/{id}", save(r.SaveResource)},
		{"DELETE", "/api/resources/{id}", remove(r.DeleteResource)},
	}
}

func list[T any](read func(school.Caller, string, school.Paging) (school.Page[T], error)) func(school.Caller, *http.Request) (any, error) {
	return func(c school.Caller, req *http.Request) (any, error) {
		p, err := paging(req)
		if err != nil {
			return nil, err
		}
		return read(c, req.URL.Query().Get("q"), p)
	}
}

func save[In, Out any](write func(school.Caller, string, In) (Out, error)) func(school.Caller, *http.Request) (any, error) {
	return func(c school.Caller, req *http.Request) (any, error) {
		var in In
		if err := decode(req, &in); err != nil {
			return nil, err
		}
		return write(c, req.PathValue("id"), in)
	}
}

func remove(del func(school.Caller, string) error) func(school.Caller, *http.Request) (any, error) {
	return func(c school.Caller, req *http.Request) (any, error) {
		return nil, del(c, req.PathValue("id"))
	}
}

func paging(req *http.Request) (school.Paging, error) {
	var p school.Paging
	for name, to := range map[string]*int{"page": &p.Page, "limit": &p.Limit} {
		if v := req.URL.Query().Get(name); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return p, school.InvalidError(name + " must be a whole number from 1")
			}
			*to = n
		}
	}
	return p, nil
}

func decode(req *http.Request, into any) error {
	if kind, _, _ := mime.ParseMediaType(req.Header.Get("Content-Type")); kind != "application/json" {
		return school.InvalidError("send the request as application/json")
	}
	d := json.NewDecoder(req.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		if tooBig := new(http.MaxBytesError); errors.As(err, &tooBig) {
			return school.InvalidError("the request is too large")
		}
		return school.InvalidError("the request is not valid: it has a wrong or unknown field")
	}
	if _, err := d.Token(); err != io.EOF {
		return school.InvalidError("the request has text after its end")
	}
	return nil
}

// New returns the whole server: the records behind auth, the sign-in routes
// in extra, and the web app in web.
func New(records *school.Records, auth Authenticator, web fs.FS, extra func(*http.ServeMux)) http.Handler {
	mux := http.NewServeMux()
	for _, route := range Routes(records, auth.Screen()) {
		mux.HandleFunc(route.Method+" "+route.Path, func(w http.ResponseWriter, req *http.Request) {
			caller, ok := auth.Authenticate(req)
			if !ok {
				WriteError(w, http.StatusUnauthorized, "Sign in first")
				return
			}
			req.Body = http.MaxBytesReader(w, req.Body, maxBody)
			out, err := route.handle(caller, req)
			if err != nil {
				writeFailure(w, err)
				return
			}
			if out == nil {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			WriteJSON(w, http.StatusOK, out)
		})
	}
	if extra != nil {
		extra(mux)
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		WriteError(w, http.StatusNotFound, "not found")
	})
	mux.Handle("/", webFiles(web))
	sameSite := http.NewCrossOriginProtection()
	sameSite.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		// The mux never sees this request, so find its route for the log.
		_, req.Pattern = mux.Handler(req)
		WriteError(w, http.StatusForbidden, "this request came from another website")
	}))
	return logged(secured(sameSite.Handler(mux)))
}

// webFiles serves the web app. A folder gives "not found" and not a list of
// its files.
func webFiles(web fs.FS) http.Handler {
	files := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		name := strings.Trim(req.URL.Path, "/")
		if info, err := fs.Stat(web, name); err == nil && info.IsDir() {
			http.NotFound(w, req)
			return
		}
		files.ServeHTTP(w, req)
	})
}

func writeFailure(w http.ResponseWriter, err error) {
	var (
		bad      school.InvalidError
		conflict school.ConflictError
	)
	switch {
	case errors.Is(err, school.ErrNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, school.ErrForbidden):
		WriteError(w, http.StatusForbidden, err.Error())
	case errors.As(err, &bad):
		WriteError(w, http.StatusBadRequest, err.Error())
	case errors.As(err, &conflict):
		WriteError(w, http.StatusConflict, err.Error())
	default:
		slog.Error("request failed", "error", err)
		WriteError(w, http.StatusInternalServerError, "something went wrong")
	}
}

// WriteJSON sends one JSON answer.
func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write answer", "error", err)
	}
}

// WriteError sends one error in the shape that the web app reads.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}

func secured(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, req)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// logged writes one line per request. It logs the route and never the query
// or the body, because a search holds the name of a child.
func logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, req)
		slog.Info("request", "route", req.Pattern, "status", sw.status, "took", time.Since(start).Round(time.Microsecond))
	})
}
