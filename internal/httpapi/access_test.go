package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/enoraminc/school-crm/internal/demo"
	"github.com/enoraminc/school-crm/internal/httpapi"
	"github.com/enoraminc/school-crm/internal/school"
)

// These tests answer one question over HTTP: who can read and change what?

// callers are the people in the tests. The last three are the ones that a
// policy usually forgets.
var callers = map[string]school.Caller{
	"admin":    {ID: "1", Name: "Admin", Role: school.RoleAdmin},
	"office":   {ID: "2", Name: "Office", Role: school.RoleOffice},
	"teacher":  {ID: "3", Name: "Teacher", Role: school.RoleTeacher, TeacherID: "tch_amara"},
	"on leave": {ID: "4", Name: "On leave", Role: school.RoleTeacher, TeacherID: "tch_sofia"},
	"unlinked": {ID: "5", Name: "Unlinked", Role: school.RoleTeacher},
	"no role":  {ID: "6", Name: "No role", Role: "parent"},
}

type fromHeader struct{}

func (fromHeader) Authenticate(req *http.Request) (school.Caller, bool) {
	c, ok := callers[req.Header.Get("Test-Caller")]
	return c, ok
}

func (fromHeader) Screen() httpapi.Screen {
	return httpapi.Screen{Notice: "Test notice", SignOut: "/test/sign-out"}
}

func newServer() http.Handler {
	web := fstest.MapFS{"index.html": {Data: []byte("app")}, "assets/app.js": {Data: []byte("code")}}
	return httpapi.New(school.NewRecords(demo.School(time.Now())), fromHeader{}, web, nil)
}

func call(t *testing.T, h http.Handler, caller, method, path, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Test-Caller", caller)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	out, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	return rec.Code, string(out)
}

// want is the status for: nobody, admin, office, teacher, on leave, unlinked, no role.
type want [7]int

var order = []string{"", "admin", "office", "teacher", "on leave", "unlinked", "no role"}

var matrix = []struct {
	method, route, path, body string
	want                      want
}{
	{"GET", "/api/session", "/api/session", "", want{401, 200, 200, 200, 200, 200, 200}},
	{"GET", "/api/dashboard", "/api/dashboard", "", want{401, 200, 200, 200, 200, 200, 403}},

	{"GET", "/api/students", "/api/students", "", want{401, 200, 200, 200, 200, 200, 403}},
	// In the teacher's class, then in somebody else's, then in the class of
	// the teacher who is on leave.
	{"GET", "/api/students/{id}", "/api/students/stu_liam", "", want{401, 200, 200, 200, 404, 404, 403}},
	{"GET", "/api/students/{id}", "/api/students/stu_mia", "", want{401, 200, 200, 404, 404, 404, 403}},
	{"GET", "/api/students/{id}", "/api/students/stu_ethan", "", want{401, 200, 200, 404, 404, 404, 403}},
	{"POST", "/api/students", "/api/students", `{"firstName":"A","lastName":"B","grade":"9"}`, want{401, 200, 200, 403, 403, 403, 403}},
	{"PATCH", "/api/students/{id}", "/api/students/stu_liam", `{"removeClassIds":["cls_lit"]}`, want{401, 200, 200, 403, 403, 403, 403}},
	{"DELETE", "/api/students/{id}", "/api/students/stu_liam", "", want{401, 204, 403, 403, 403, 403, 403}},

	{"GET", "/api/teachers", "/api/teachers", "", want{401, 200, 200, 200, 200, 200, 403}},
	{"POST", "/api/teachers", "/api/teachers", `{"name":"A","email":"a@school.example"}`, want{401, 200, 403, 403, 403, 403, 403}},
	{"PATCH", "/api/teachers/{id}", "/api/teachers/tch_sofia", `{"status":"active"}`, want{401, 200, 403, 403, 403, 403, 403}},
	{"DELETE", "/api/teachers/{id}", "/api/teachers/tch_none", "", want{401, 404, 403, 403, 403, 403, 403}},

	{"GET", "/api/classes", "/api/classes", "", want{401, 200, 200, 200, 200, 200, 403}},
	{"POST", "/api/classes", "/api/classes", `{"name":"A","grade":"9"}`, want{401, 200, 200, 403, 403, 403, 403}},
	{"PATCH", "/api/classes/{id}", "/api/classes/cls_hist", `{"teacherId":"tch_amara"}`, want{401, 200, 200, 403, 403, 403, 403}},
	{"DELETE", "/api/classes/{id}", "/api/classes/cls_hist", "", want{401, 204, 403, 403, 403, 403, 403}},

	{"GET", "/api/leads", "/api/leads", "", want{401, 200, 200, 403, 403, 403, 403}},
	{"POST", "/api/leads", "/api/leads", `{"studentName":"A","guardianName":"B","gradeApplying":"9"}`, want{401, 200, 200, 403, 403, 403, 403}},
	{"PATCH", "/api/leads/{id}", "/api/leads/lead_pia", `{"notes":"x"}`, want{401, 200, 200, 403, 403, 403, 403}},
	{"POST", "/api/leads/{id}/stage", "/api/leads/lead_pia/stage", `{"stage":"tour"}`, want{401, 200, 200, 403, 403, 403, 403}},
	// A teacher gets 403 for a lead that does not exist too, so the answer
	// does not tell which families applied.
	{"POST", "/api/leads/{id}/stage", "/api/leads/lead_none/stage", `{"stage":"tour"}`, want{401, 404, 404, 403, 403, 403, 403}},
	{"DELETE", "/api/leads/{id}", "/api/leads/lead_pia", "", want{401, 204, 403, 403, 403, 403, 403}},

	{"GET", "/api/resources", "/api/resources", "", want{401, 200, 200, 200, 200, 200, 403}},
	{"POST", "/api/resources", "/api/resources", `{"title":"A","grade":"9"}`, want{401, 200, 403, 200, 403, 403, 403}},
	// The teacher's own, then a colleague's.
	{"PATCH", "/api/resources/{id}", "/api/resources/res_quad", `{"title":"A"}`, want{401, 200, 403, 200, 403, 403, 403}},
	{"PATCH", "/api/resources/{id}", "/api/resources/res_gatsby", `{"title":"A"}`, want{401, 200, 403, 403, 403, 403, 403}},
	{"DELETE", "/api/resources/{id}", "/api/resources/res_quad", "", want{401, 204, 403, 204, 403, 403, 403}},
	{"DELETE", "/api/resources/{id}", "/api/resources/res_gatsby", "", want{401, 204, 403, 403, 403, 403, 403}},
}

func TestAccessMatrix(t *testing.T) {
	for _, row := range matrix {
		for i, caller := range order {
			// A new server each time, so one row cannot help another.
			status, body := call(t, newServer(), caller, row.method, row.path, row.body)
			if status != row.want[i] {
				t.Errorf("%s %s as %q: got %d, want %d (%s)", row.method, row.path, caller, status, row.want[i], strings.TrimSpace(body))
			}
		}
	}
}

func TestEveryRouteIsInTheMatrix(t *testing.T) {
	covered := map[string]bool{}
	for _, row := range matrix {
		covered[row.method+" "+row.route] = true
	}
	for _, route := range httpapi.Routes(school.NewRecords(school.Data{}), httpapi.Screen{}) {
		if !covered[route.Method+" "+route.Path] {
			t.Errorf("%s %s has no row in the access matrix", route.Method, route.Path)
		}
	}
}

func TestClosedBuildRefusesEverything(t *testing.T) {
	h := httpapi.New(school.NewRecords(demo.School(time.Now())), httpapi.Closed{}, fstest.MapFS{}, nil)
	for _, row := range matrix {
		if status, _ := call(t, h, "admin", row.method, row.path, row.body); status != http.StatusUnauthorized {
			t.Errorf("%s %s: got %d, want 401", row.method, row.path, status)
		}
	}
	if status, _ := call(t, h, "", "POST", "/api/demo/sign-in", `{"account":"usr_admin"}`); status != http.StatusNotFound {
		t.Errorf("demo sign-in: got %d, want 404", status)
	}
}

// TestTeacherAnswersHoldNoHiddenText reads everything a teacher can read, and
// looks for each piece of text that a teacher must not see.
func TestTeacherAnswersHoldNoHiddenText(t *testing.T) {
	data := demo.School(time.Now())
	mine := map[string]bool{"cls_alg2": true, "cls_phys": true}
	var hidden, shown []string
	for _, s := range data.Students {
		own := slices.ContainsFunc(s.ClassIDs, func(id string) bool { return mine[id] })
		if own {
			shown = append(shown, s.ID)
		} else {
			hidden = append(hidden, s.ID, s.FirstName+`","lastName":"`+s.LastName)
		}
		for _, g := range s.Guardians {
			hidden = append(hidden, g.Email, g.Phone)
			if !own {
				hidden = append(hidden, g.Name)
			}
		}
		if s.Notes != "" {
			hidden = append(hidden, s.Notes)
		}
	}
	for _, l := range data.Leads {
		hidden = append(hidden, l.ID, l.StudentName, l.GuardianName, l.Email, l.Phone, l.Notes)
	}

	h := newServer()
	paths := []string{"/api/session", "/api/dashboard", "/api/leads"}
	for _, list := range []string{"students", "teachers", "classes", "resources"} {
		paths = append(paths, "/api/"+list, "/api/"+list+"?limit=100", "/api/"+list+"?q=a", "/api/"+list+"?page=2&limit=1")
	}
	for _, s := range data.Students {
		paths = append(paths, "/api/students/"+s.ID)
	}
	for _, c := range data.Classes {
		paths = append(paths, "/api/students?classId="+c.ID)
	}
	var all strings.Builder
	for _, path := range paths {
		_, body := call(t, h, "teacher", "GET", path, "")
		all.WriteString(body)
		for _, text := range hidden {
			if text != "" && strings.Contains(body, text) {
				t.Errorf("GET %s shows a teacher %q", path, text)
			}
		}
	}
	// Without this the test would pass on empty answers.
	for _, id := range shown {
		if !strings.Contains(all.String(), id) {
			t.Errorf("the teacher never saw their own student %s", id)
		}
	}
	// And this shows that the search above can find such text at all.
	_, office := call(t, h, "office", "GET", "/api/students?limit=100", "")
	if !strings.Contains(office, "rachel.carter@family.example") || !strings.Contains(office, "Only his mother may collect him.") {
		t.Error("the office does not get guardian contacts and notes")
	}
}

// A search must not confirm a value that it does not show.
func TestTeacherSearchIsNotAnOracle(t *testing.T) {
	h := newServer()
	for query, want := range map[string]int{
		"liam": 1, "Rachel Carter": 1, // their student, and the guardian's name
		"rachel.carter@": 0, "555-0107": 0, // hidden fields of their student
		"mia": 0, "Karim": 0, // a student in somebody else's class
	} {
		_, body := call(t, h, "teacher", "GET", "/api/students?q="+strings.ReplaceAll(query, " ", "+"), "")
		var page school.Page[school.Student]
		if err := json.Unmarshal([]byte(body), &page); err != nil {
			t.Fatal(err)
		}
		if page.Total != want || len(page.Items) != want {
			t.Errorf("search %q: total %d with %d items, want %d", query, page.Total, len(page.Items), want)
		}
	}
	_, office := call(t, h, "office", "GET", "/api/students?q=555-0107", "")
	if !strings.Contains(office, "stu_liam") {
		t.Error("the office cannot find a student by the guardian's phone")
	}
}

func TestHiddenAndMissingStudentsLookTheSame(t *testing.T) {
	h := newServer()
	s1, hidden := call(t, h, "teacher", "GET", "/api/students/stu_mia", "")
	s2, missing := call(t, h, "teacher", "GET", "/api/students/stu_none", "")
	if s1 != s2 || hidden != missing {
		t.Errorf("hidden: %d %s, missing: %d %s", s1, hidden, s2, missing)
	}
}

func TestAccessFollowsTheRecordsAtOnce(t *testing.T) {
	h := newServer()
	see := func(id string) int {
		status, _ := call(t, h, "teacher", "GET", "/api/students/"+id, "")
		return status
	}
	do := func(method, path, body string) {
		t.Helper()
		if status, out := call(t, h, "admin", method, path, body); status >= 300 {
			t.Fatalf("%s %s: %d %s", method, path, status, out)
		}
	}
	if see("stu_mia") != 404 {
		t.Fatal("the teacher sees a student of another class")
	}
	do("PATCH", "/api/classes/cls_hist", `{"teacherId":"tch_amara"}`)
	if see("stu_mia") != 200 {
		t.Error("the new teacher of the class does not see the student")
	}
	do("PATCH", "/api/classes/cls_hist", `{"removeTeacher":true}`)
	if see("stu_mia") != 404 {
		t.Error("the old teacher of the class still sees the student")
	}
	if status, _ := call(t, h, "unlinked", "GET", "/api/students/stu_mia", ""); status != 404 {
		t.Error("a teacher without a record sees the class that has no teacher")
	}
	do("PATCH", "/api/teachers/tch_amara", `{"status":"inactive"}`)
	if see("stu_liam") != 404 {
		t.Error("a teacher who left still sees students")
	}
}

// The README names this choice: only the class list decides, so a student who
// has graduated stays visible, and keeps a place, until the office acts.
func TestStudentStatusDoesNotChangeAccess(t *testing.T) {
	h := newServer()
	for _, status := range []string{"inactive", "graduated"} {
		if code, out := call(t, h, "office", "PATCH", "/api/students/stu_liam", `{"status":"`+status+`"}`); code != 200 {
			t.Fatal(code, out)
		}
		if code, _ := call(t, h, "teacher", "GET", "/api/students/stu_liam", ""); code != 200 {
			t.Errorf("%s: the teacher gets %d, want 200", status, code)
		}
		if _, body := call(t, h, "office", "GET", "/api/classes?q=Algebra", ""); !strings.Contains(body, `"enrolled":2`) {
			t.Errorf("%s: the place is not counted: %s", status, body)
		}
	}
}

func TestTeacherDashboardCountsOwnStudentsOnly(t *testing.T) {
	h := newServer()
	var d school.Dashboard
	_, body := call(t, h, "teacher", "GET", "/api/dashboard", "")
	if err := json.Unmarshal([]byte(body), &d); err != nil {
		t.Fatal(err)
	}
	if d.Students != 4 || d.Classes != 2 || d.Admissions != nil {
		t.Errorf("got %d students, %d classes, admissions %v; want 4, 2 and none", d.Students, d.Classes, d.Admissions)
	}
	_, body = call(t, h, "office", "GET", "/api/dashboard", "")
	if err := json.Unmarshal([]byte(body), &d); err != nil {
		t.Fatal(err)
	}
	if d.Students != 10 || d.Classes != 8 || d.Admissions == nil || d.Admissions.OpenLeads != 7 {
		t.Errorf("the office got %+v", d)
	}
}

// The table in the README is the policy, not a description of it.
func TestReadmeShowsThePolicy(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	b.WriteString("| | Admin | Office | Teacher |\n| --- | :-: | :-: | :-: |\n")
	for _, rule := range school.Rules {
		b.WriteString("| " + rule.Means + " |")
		for _, role := range []school.Role{school.RoleAdmin, school.RoleOffice, school.RoleTeacher} {
			if slices.Contains(rule.Roles, role) {
				b.WriteString(" yes |")
			} else {
				b.WriteString(" - |")
			}
		}
		b.WriteString("\n")
	}
	if !strings.Contains(strings.ReplaceAll(string(raw), "\r\n", "\n"), b.String()) {
		t.Errorf("README.md does not hold this table:\n%s", b.String())
	}
}
