package demo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/enoraminc/school-crm/internal/httpapi"
	"github.com/enoraminc/school-crm/internal/school"
)

func newDemo() (*SignIn, http.Handler) {
	s := NewSignIn()
	h := httpapi.New(school.NewRecords(School(time.Now())), s, fstest.MapFS{}, s.Routes)
	return s, ThisComputerOnly(h)
}

func send(h http.Handler, method, path, body string, cookies ...*http.Cookie) *http.Response {
	req := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(body))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

func TestSignInAndOut(t *testing.T) {
	s, h := newDemo()
	if got := send(h, "GET", "/api/session", "").StatusCode; got != 401 {
		t.Fatalf("before: %d", got)
	}
	res := send(h, "POST", "/api/demo/sign-in", `{"account":"usr_amara"}`)
	if res.StatusCode != 204 || len(res.Cookies()) != 1 {
		t.Fatalf("sign-in: %d", res.StatusCode)
	}
	c := res.Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Errorf("cookie: %+v", c)
	}
	if got := send(h, "GET", "/api/leads", "", c).StatusCode; got != 403 {
		t.Errorf("a demo teacher reads leads: %d", got)
	}
	if got := send(h, "GET", "/api/session", "", c).StatusCode; got != 200 {
		t.Errorf("signed in: %d", got)
	}
	send(h, "POST", "/api/demo/sign-out", "", c)
	if got := send(h, "GET", "/api/session", "", c).StatusCode; got != 401 {
		t.Errorf("the old cookie works after sign-out: %d", got)
	}

	c = send(h, "POST", "/api/demo/sign-in", `{"account":"usr_admin"}`).Cookies()[0]
	s.now = func() time.Time { return time.Now().Add(sessionLife + time.Second) }
	if got := send(h, "GET", "/api/session", "", c).StatusCode; got != 401 {
		t.Errorf("the session never ends: %d", got)
	}
	if got := send(h, "POST", "/api/demo/sign-in", `{"account":"usr_none"}`).StatusCode; got != 400 {
		t.Errorf("unknown account: %d", got)
	}
}

func TestSessionsDoNotPileUp(t *testing.T) {
	s, _ := newDemo()
	for range 2*maxSessions + 1 {
		s.start(Accounts[0])
		if len(s.sessions) > maxSessions {
			t.Fatalf("%d sessions, want at most %d", len(s.sessions), maxSessions)
		}
	}
}

func TestDemoSaysThatItIsOne(t *testing.T) {
	_, h := newDemo()
	c := send(h, "POST", "/api/demo/sign-in", `{"account":"usr_office"}`).Cookies()[0]
	var session struct{ Notice, SignOut string }
	if err := json.NewDecoder(send(h, "GET", "/api/session", "", c).Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(session.Notice, "Demo") {
		t.Errorf("notice: %q", session.Notice)
	}
	if got := send(h, "POST", session.SignOut, "", c).StatusCode; got != 204 {
		t.Errorf("sign out at %q: %d", session.SignOut, got)
	}
}

func TestDemoAnswersOnThisComputerOnly(t *testing.T) {
	_, h := newDemo()
	for host, want := range map[string]int{
		"localhost": 200, "localhost:8080": 200, "127.0.0.1:8080": 200, "[::1]:8080": 200, "[::1]": 200,
		"crm.example": 403, "localhost.crm.example": 403, "10.0.0.5:8080": 403, "": 403,
	} {
		req := httptest.NewRequest("GET", "/api/demo/accounts", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("host %q: got %d, want %d", host, rec.Code, want)
		}
	}
	for _, addr := range []string{":8080", "0.0.0.0:8080", "[::]:8080", "10.0.0.5:8080"} {
		if IsLoopback(addr) {
			t.Errorf("%s counts as this computer", addr)
		}
	}
}

// The demo school must be valid by the rules of the real one, and it must
// hold no address or number that could be somebody's.
func TestDemoSchoolIsInvented(t *testing.T) {
	data := School(time.Now())
	r := school.NewRecords(data)
	admin := Accounts[0]
	for _, s := range data.Students {
		if _, err := r.SaveStudent(admin, s.ID, school.StudentInput{}); err != nil {
			t.Errorf("%s: %v", s.ID, err)
		}
	}
	for _, x := range data.Teachers {
		if _, err := r.SaveTeacher(admin, x.ID, school.TeacherInput{}); err != nil {
			t.Errorf("%s: %v", x.ID, err)
		}
	}
	for _, c := range data.Classes {
		if _, err := r.SaveClass(admin, c.ID, school.ClassInput{}); err != nil {
			t.Errorf("%s: %v", c.ID, err)
		}
	}
	for _, l := range data.Leads {
		if _, err := r.SaveLead(admin, l.ID, school.LeadInput{}); err != nil {
			t.Errorf("%s: %v", l.ID, err)
		}
	}
	for _, x := range data.Resources {
		if _, err := r.SaveResource(admin, x.ID, school.ResourceInput{}); err != nil {
			t.Errorf("%s: %v", x.ID, err)
		}
	}
	phone := regexp.MustCompile(`^555-01\d\d$`)
	check := func(id, email, number string) {
		if !strings.HasSuffix(email, ".example") || !phone.MatchString(number) {
			t.Errorf("%s: %s %s", id, email, number)
		}
	}
	for _, s := range data.Students {
		for _, g := range s.Guardians {
			check(s.ID, g.Email, g.Phone)
		}
	}
	for _, x := range data.Teachers {
		check(x.ID, x.Email, x.Phone)
	}
	for _, l := range data.Leads {
		check(l.ID, l.Email, l.Phone)
	}
}
