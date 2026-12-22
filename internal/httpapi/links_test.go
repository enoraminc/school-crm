package httpapi_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/enoraminc/school-crm/internal/school"
)

// A client may know only a part of the class list or of the faculty. These
// tests make sure that it cannot drop a link by leaving it out: whoever ends
// a link has to name it.

func classesOf(t *testing.T, body string) []string {
	t.Helper()
	var s school.Student
	if err := json.Unmarshal([]byte(body), &s); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return s.ClassIDs
}

func TestStudentLeavesAClassOnlyByName(t *testing.T) {
	h := newServer() // Zoe takes cls_alg2 and cls_lit
	for _, step := range []struct {
		body   string
		status int
		want   []string
	}{
		// A whole list could be an incomplete one, so there is no such field.
		{`{"classIds":[]}`, 400, []string{"cls_alg2", "cls_lit"}},
		{`{"classIds":["cls_lit"]}`, 400, []string{"cls_alg2", "cls_lit"}},
		{`{"addClassIds":[],"removeClassIds":[]}`, 200, []string{"cls_alg2", "cls_lit"}},
		{`{"addClassIds":["cls_pe"]}`, 200, []string{"cls_alg2", "cls_lit", "cls_pe"}},
		{`{"addClassIds":["cls_pe"]}`, 200, []string{"cls_alg2", "cls_lit", "cls_pe"}},
		{`{"removeClassIds":["cls_alg2"]}`, 200, []string{"cls_lit", "cls_pe"}},
		{`{"removeClassIds":["cls_alg2"]}`, 200, []string{"cls_lit", "cls_pe"}},
		{`{"addClassIds":["cls_bio"],"removeClassIds":["cls_pe"]}`, 200, []string{"cls_lit", "cls_bio"}},
		{`{"addClassIds":["cls_pe"],"removeClassIds":["cls_pe"]}`, 400, []string{"cls_lit", "cls_bio"}},
		{`{"addClassIds":["cls_none"]}`, 400, []string{"cls_lit", "cls_bio"}},
	} {
		if status, out := call(t, h, "office", "PATCH", "/api/students/stu_zoe", step.body); status != step.status {
			t.Errorf("%s: got %d, want %d (%s)", step.body, status, step.status, out)
		}
		_, body := call(t, h, "office", "GET", "/api/students/stu_zoe", "")
		if got := classesOf(t, body); !slices.Equal(got, step.want) {
			t.Errorf("after %s: classes %v, want %v", step.body, got, step.want)
		}
	}
}

func TestNewStudentJoinsClasses(t *testing.T) {
	status, body := call(t, newServer(), "office", "POST", "/api/students",
		`{"firstName":"A","lastName":"B","grade":"9","addClassIds":["cls_pe","cls_hist"]}`)
	if status != 200 || !slices.Equal(classesOf(t, body), []string{"cls_pe", "cls_hist"}) {
		t.Errorf("%d %s", status, body)
	}
}

func TestClassLosesItsTeacherOnlyOnPurpose(t *testing.T) {
	h := newServer() // Diego teaches cls_hist
	// The refusal tells the author of a client what to send instead.
	if _, out := call(t, h, "office", "PATCH", "/api/classes/cls_hist", `{"teacherId":""}`); !strings.Contains(out, "removeTeacher") {
		t.Errorf("empty teacher: %s", out)
	}
	for _, step := range []struct {
		body   string
		status int
		want   string
	}{
		{`{"room":"C-302"}`, 200, "tch_diego"},
		{`{"teacherId":""}`, 400, "tch_diego"},
		{`{"teacherId":"tch_none"}`, 400, "tch_diego"},
		{`{"teacherId":"tch_mei","removeTeacher":true}`, 400, "tch_diego"},
		{`{"removeTeacher":false}`, 200, "tch_diego"},
		{`{"teacherId":"tch_mei"}`, 200, "tch_mei"},
		{`{"removeTeacher":true}`, 200, ""},
	} {
		if status, out := call(t, h, "office", "PATCH", "/api/classes/cls_hist", step.body); status != step.status {
			t.Errorf("%s: got %d, want %d (%s)", step.body, status, step.status, out)
		}
		_, body := call(t, h, "office", "GET", "/api/classes?q=World+History", "")
		if !strings.Contains(body, `"teacherId":"`+step.want+`"`) {
			t.Errorf("after %s: want teacher %q: %s", step.body, step.want, body)
		}
	}
}
