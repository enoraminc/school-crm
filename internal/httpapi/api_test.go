package httpapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/enoraminc/school-crm/internal/school"
)

// A web address goes into a link, so only http and https may be stored.
func TestResourceLinkMustBeAWebAddress(t *testing.T) {
	h := newServer()
	for link, want := range map[string]int{
		"https://library.example/a": 200, "http://library.example/a": 200, "": 200,
		"javascript:alert(1)": 400, "JavaScript:alert(1)": 400, " javascript:alert(1)": 400,
		"data:text/html,x": 400, "//library.example": 400, "https:": 400, "https://user:pw@library.example": 400,
	} {
		body := fmt.Sprintf(`{"title":"A","grade":"9","url":%q}`, link)
		if status, out := call(t, h, "admin", "POST", "/api/resources", body); status != want {
			t.Errorf("link %q: got %d, want %d (%s)", link, status, want, out)
		}
	}
}

func TestChangeKeepsWhatItDoesNotSend(t *testing.T) {
	h := newServer()
	if status, out := call(t, h, "office", "PATCH", "/api/students/stu_ava", `{"grade":"12"}`); status != 200 {
		t.Fatal(status, out)
	}
	_, body := call(t, h, "office", "GET", "/api/students/stu_ava", "")
	for _, text := range []string{`"grade":"12"`, "Marcus Johnson", "Denise Johnson", "cls_bio"} {
		if !strings.Contains(body, text) {
			t.Errorf("after a change of grade, %s is gone: %s", text, body)
		}
	}
}

func TestListsAreNeverNull(t *testing.T) {
	h := newServer()
	for path, body := range map[string]string{
		"/api/students":  `{"firstName":"A","lastName":"B","grade":"9"}`,
		"/api/teachers":  `{"name":"A","email":"a@school.example"}`,
		"/api/resources": `{"title":"A","grade":"9"}`,
	} {
		if _, out := call(t, h, "admin", "POST", path, body); strings.Contains(out, "null") {
			t.Errorf("POST %s: %s", path, out)
		}
	}
	if _, out := call(t, h, "admin", "GET", "/api/students?q=nobody", ""); !strings.Contains(out, `"items":[]`) {
		t.Errorf("empty list: %s", out)
	}
}

func TestPaging(t *testing.T) {
	h := newServer()
	for query, want := range map[string]int{
		"limit=5": 5, "limit=5&page=3": 2, "limit=5&page=4": 0, "limit=1000000": 12,
		"limit=12&page=2": 0, "page=9223372036854775807&limit=100": 0,
	} {
		status, body := call(t, h, "admin", "GET", "/api/students?"+query, "")
		var page school.Page[school.Student]
		if err := json.Unmarshal([]byte(body), &page); err != nil || status != 200 {
			t.Fatalf("%s: %d %s %v", query, status, body, err)
		}
		if len(page.Items) != want || page.Total != 12 {
			t.Errorf("%s: %d items of %d, want %d of 12", query, len(page.Items), page.Total, want)
		}
	}
	for _, query := range []string{"page=0", "page=-1", "limit=x", "page=99999999999999999999"} {
		if status, _ := call(t, h, "admin", "GET", "/api/students?"+query, ""); status != 400 {
			t.Errorf("%s: got %d, want 400", query, status)
		}
	}
}

func TestBadInputIsRefused(t *testing.T) {
	h := newServer()
	for _, body := range []string{
		``, `{`, `[]`, `{"firstName":"A","lastName":"B","grade":"9"} {}`,
		`{"firstName":"A","lastName":"B","grade":"9","id":"stu_liam"}`,
		`{"firstName":"  ","lastName":"B","grade":"9"}`,
		`{"firstName":"A","lastName":"B","grade":"13"}`,
		`{"firstName":"A","lastName":"B","grade":"9","status":"expelled"}`,
		`{"firstName":"A","lastName":"B","grade":"9","addClassIds":["cls_none"]}`,
		`{"firstName":"A","lastName":"B","grade":"9","guardians":[{"name":"","relation":"Mother"}]}`,
		`{"firstName":"A","lastName":"B","grade":"9","guardians":[{"name":"C","email":"not an address"}]}`,
		`{"firstName":"` + strings.Repeat("a", 121) + `","lastName":"B","grade":"9"}`,
	} {
		if status, out := call(t, h, "admin", "POST", "/api/students", body); status != 400 {
			t.Errorf("%.80s: got %d, want 400 (%s)", body, status, out)
		}
	}
	req := httptest.NewRequest("POST", "/api/students", strings.NewReader(`{"firstName":"A","lastName":"B","grade":"9"}`))
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Test-Caller", "admin")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Errorf("text/plain: got %d, want 400", rec.Code)
	}
}

func TestAnotherSiteCannotSendChanges(t *testing.T) {
	h := newServer()
	req := httptest.NewRequest("DELETE", "/api/students/stu_liam", nil)
	req.Header.Set("Test-Caller", "admin")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("got %d, want 403", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `{"error":`) || rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("the answer is not in the shape of every other error: %s", rec.Body)
	}
	if status, _ := call(t, h, "admin", "GET", "/api/students/stu_liam", ""); status != 200 {
		t.Error("the student is gone")
	}
}

// Spaces around a note are dropped, so without the size limit this change
// would be accepted.
func TestLargeRequestIsRefused(t *testing.T) {
	h := newServer()
	for size, want := range map[int]int{60_000: 200, 70_000: 400} {
		status, out := call(t, h, "office", "PATCH", "/api/students/stu_liam", `{"notes":"`+strings.Repeat(" ", size)+`"}`)
		if status != want || want == 400 && !strings.Contains(out, "too large") {
			t.Errorf("%d bytes: got %d, want %d (%s)", size, status, want, out)
		}
	}
}

func TestFoldersAreNotListed(t *testing.T) {
	h := newServer()
	for path, want := range map[string]int{"/": 200, "/assets/app.js": 200, "/assets/": 404, "/assets": 404, "/none": 404} {
		if status, out := call(t, h, "", "GET", path, ""); status != want {
			t.Errorf("%s: got %d, want %d (%s)", path, status, want, out)
		}
	}
}

// The web app draws its buttons from this list.
func TestSessionOffersOnlyWhatWorks(t *testing.T) {
	h := newServer()
	for caller, want := range map[string]bool{"teacher": true, "on leave": false, "unlinked": false, "office": false} {
		_, body := call(t, h, caller, "GET", "/api/session", "")
		if got := strings.Contains(body, `"resources.write.own"`); got != want {
			t.Errorf("%s is offered to add resources: %v, want %v", caller, got, want)
		}
	}
}

// The words on the screen come from the sign-in in use, so a real one does
// not show the text or the address of the demo.
func TestSessionDescribesTheSignIn(t *testing.T) {
	_, body := call(t, newServer(), "office", "GET", "/api/session", "")
	for _, text := range []string{`"notice":"Test notice"`, `"signOut":"/test/sign-out"`} {
		if !strings.Contains(body, text) {
			t.Errorf("no %s in %s", text, body)
		}
	}
}

func TestLogHoldsNoNames(t *testing.T) {
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(old)
	h := newServer()
	call(t, h, "office", "GET", "/api/students?q=Carter", "")
	call(t, h, "office", "GET", "/api/students/stu_liam", "")
	call(t, h, "office", "PATCH", "/api/students/stu_liam", `{"notes":"Carter"}`)
	if !strings.Contains(log.String(), "/api/students/{id}") {
		t.Errorf("the log has no route: %s", log.String())
	}
	log.Reset()
	req := httptest.NewRequest("DELETE", "/api/students/stu_liam", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if !strings.Contains(log.String(), "/api/students/{id}") {
		t.Errorf("a blocked request is logged without its route: %s", log.String())
	}
	if strings.Contains(log.String(), "Carter") || strings.Contains(log.String(), "stu_liam") {
		t.Errorf("the log names a student: %s", log.String())
	}
}

func TestHeaders(t *testing.T) {
	h := newServer()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || rec.Body.String() != "app" {
		t.Fatalf("web app: %d %s", rec.Code, rec.Body)
	}
	for name, want := range map[string]string{
		"Content-Security-Policy": "default-src 'self'", "X-Content-Type-Options": "nosniff", "Cache-Control": "no-store",
	} {
		if !strings.Contains(rec.Header().Get(name), want) {
			t.Errorf("%s: %q", name, rec.Header().Get(name))
		}
	}
	if status, body := call(t, h, "admin", "GET", "/api/none", ""); status != 404 || !strings.Contains(body, "error") {
		t.Errorf("unknown address: %d %s", status, body)
	}
}
