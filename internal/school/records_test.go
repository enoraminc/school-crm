package school

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

var admin = Caller{ID: "1", Name: "Admin", Role: RoleAdmin}

func ptr[T any](v T) *T { return &v }

func small() *Records {
	return NewRecords(Data{
		Teachers: []Teacher{{ID: "t1", Name: "T", Status: TeacherActive}},
		Classes:  []Class{{ID: "c1", Name: "One", Grade: "9", TeacherID: "t1", Capacity: 3}},
		Students: []Student{{ID: "s1", FirstName: "A", LastName: "B", Grade: "9", Status: StudentActive,
			ClassIDs: []string{"c1"}, Guardians: []Guardian{{Name: "G"}}}},
		Leads:     []Lead{{ID: "l1", StudentName: "L", Stage: StageInquiry}},
		Resources: []Resource{{ID: "r1", Title: "R", TeacherID: "t1"}},
	})
}

func newStudent(classes ...string) StudentInput {
	return StudentInput{FirstName: ptr("N"), LastName: ptr("N"), Grade: ptr("9"), AddClassIDs: classes}
}

func TestStoredRecordsCannotBeChangedFromOutside(t *testing.T) {
	r := small()
	s, err := r.Student(admin, "s1")
	if err != nil {
		t.Fatal(err)
	}
	s.Guardians[0].Name, s.ClassIDs[0] = "changed", "changed"

	guardians := []Guardian{{Name: "Sent"}}
	if _, err := r.SaveStudent(admin, "s1", StudentInput{Guardians: &guardians}); err != nil {
		t.Fatal(err)
	}
	guardians[0].Name = "changed"

	s, _ = r.Student(admin, "s1")
	if s.Guardians[0].Name != "Sent" || s.ClassIDs[0] != "c1" {
		t.Errorf("got %+v", s)
	}
}

func TestRefusedChangeLeavesTheRecordAlone(t *testing.T) {
	r := small()
	if _, err := r.SaveStudent(admin, "s1", StudentInput{FirstName: ptr("New"), Grade: ptr("99")}); err == nil {
		t.Fatal("grade 99 was accepted")
	}
	if s, _ := r.Student(admin, "s1"); s.FirstName != "A" {
		t.Errorf("first name is now %q", s.FirstName)
	}
}

func TestClassCapacityHoldsWhenRequestsRace(t *testing.T) {
	r := small() // three places, one taken
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		in   int
		full int
	)
	for range 40 {
		wg.Go(func() {
			_, err := r.SaveStudent(admin, "", newStudent("c1"))
			mu.Lock()
			defer mu.Unlock()
			var conflict ConflictError
			switch {
			case err == nil:
				in++
			case errors.As(err, &conflict):
				full++
			default:
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if in != 2 || full != 38 {
		t.Errorf("%d got in and %d did not, want 2 and 38", in, full)
	}
	// A student who has a place keeps it in a full class.
	if _, err := r.SaveStudent(admin, "s1", StudentInput{AddClassIDs: []string{"c1"}}); err != nil {
		t.Error(err)
	}
	var conflict ConflictError
	if _, err := r.SaveClass(admin, "c1", ClassInput{Capacity: ptr(2)}); !errors.As(err, &conflict) {
		t.Errorf("capacity below the head count: %v", err)
	}
}

func TestHeadCountFollowsStudents(t *testing.T) {
	r := small()
	count := func() int {
		page, err := r.Classes(admin, "", Paging{})
		if err != nil {
			t.Fatal(err)
		}
		return page.Items[0].Enrolled
	}
	if count() != 1 {
		t.Fatalf("start: %d", count())
	}
	if err := r.DeleteStudent(admin, "s1"); err != nil {
		t.Fatal(err)
	}
	if count() != 0 {
		t.Errorf("after the student was deleted: %d", count())
	}
}

func TestDeletingAClassTakesItOffTheStudents(t *testing.T) {
	r := small()
	if err := r.DeleteClass(admin, "c1"); err != nil {
		t.Fatal(err)
	}
	if s, _ := r.Student(admin, "s1"); len(s.ClassIDs) != 0 {
		t.Errorf("student still has %v", s.ClassIDs)
	}
}

func TestDeletingATeacher(t *testing.T) {
	r := small()
	var conflict ConflictError
	if err := r.DeleteTeacher(admin, "t1"); !errors.As(err, &conflict) {
		t.Fatalf("teacher with a class: %v", err)
	}
	if _, err := r.SaveClass(admin, "c1", ClassInput{RemoveTeacher: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteTeacher(admin, "t1"); err != nil {
		t.Fatal(err)
	}
	page, _ := r.Resources(admin, "", "", Paging{})
	if page.Items[0].TeacherID != "" {
		t.Errorf("resource still belongs to %q", page.Items[0].TeacherID)
	}
}

func TestPipelineShowsEveryLead(t *testing.T) {
	r := small()
	for i := range 150 {
		if _, err := r.SaveLead(admin, "", LeadInput{
			StudentName: ptr(fmt.Sprint(i)), GuardianName: ptr("G"), GradeApplying: ptr("9"),
		}); err != nil {
			t.Fatal(err)
		}
	}
	columns, err := r.Pipeline(admin)
	if err != nil {
		t.Fatal(err)
	}
	d, err := r.Dashboard(admin)
	if err != nil {
		t.Fatal(err)
	}
	if len(columns) != len(Stages) || len(columns[0].Leads) != 151 || d.Admissions.OpenLeads != 151 {
		t.Errorf("%d columns, %d in the first, %d open", len(columns), len(columns[0].Leads), d.Admissions.OpenLeads)
	}
}

func TestLeadHistoryIsUnbroken(t *testing.T) {
	r := small()
	var wg sync.WaitGroup
	for i := range 60 {
		wg.Go(func() {
			if _, err := r.MoveLead(admin, "l1", Stages[i%3], ""); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	columns, _ := r.Pipeline(admin)
	at := StageInquiry
	for _, column := range columns {
		for _, l := range column.Leads {
			for _, a := range l.Activities {
				if !strings.HasPrefix(a.Note, "Moved from "+at+" to ") || a.Actor != "Admin" {
					t.Fatalf("after %s: %+v", at, a)
				}
				at = strings.TrimPrefix(a.Note, "Moved from "+at+" to ")
			}
			if l.Stage != at {
				t.Errorf("history ends at %s, stage is %s", at, l.Stage)
			}
		}
	}
	if _, err := r.MoveLead(admin, "l1", "won", ""); err == nil {
		t.Error("an unknown stage was accepted")
	}
}

func TestNewResourceBelongsToTheTeacherWhoAddsIt(t *testing.T) {
	r := small()
	teacher := Caller{ID: "2", Name: "T", Role: RoleTeacher, TeacherID: "t1"}
	in := ResourceInput{Title: ptr("New"), Grade: ptr("9")}
	mine, err := r.SaveResource(teacher, "", in)
	if err != nil || mine.TeacherID != "t1" {
		t.Errorf("teacher: %+v %v", mine, err)
	}
	theirs, err := r.SaveResource(admin, "", in)
	if err != nil || theirs.TeacherID != "" {
		t.Errorf("admin: %+v %v", theirs, err)
	}
	// An admin who corrects it does not take it over.
	fixed, err := r.SaveResource(admin, mine.ID, ResourceInput{Title: ptr("Fixed")})
	if err != nil || fixed.TeacherID != "t1" {
		t.Errorf("after a correction: %+v %v", fixed, err)
	}
}
