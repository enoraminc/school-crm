// Package school holds the records of one school and the rules for who may
// read and change them.
//
// Every method that touches a record takes the Caller first. There is no way
// to ask this package for a student without saying who is asking.
package school

import "time"

// Student statuses.
const (
	StudentActive    = "active"
	StudentInactive  = "inactive"
	StudentGraduated = "graduated"
)

// Teacher statuses.
const (
	TeacherActive   = "active"
	TeacherOnLeave  = "on-leave"
	TeacherInactive = "inactive"
)

// Admissions stages, in funnel order.
const (
	StageInquiry     = "inquiry"
	StageTour        = "tour"
	StageApplication = "application"
	StageReview      = "review"
	StageEnrolled    = "enrolled"
	StageDeclined    = "declined"
)

var (
	// Grades is every grade the school teaches.
	Grades = []string{"9", "10", "11", "12"}
	// Stages is every admissions stage, in funnel order.
	Stages = []string{StageInquiry, StageTour, StageApplication, StageReview, StageEnrolled, StageDeclined}
	// ResourceTypes is every kind of entry in the resource library.
	ResourceTypes = []string{"lesson-plan", "worksheet", "video", "link", "assessment"}

	studentStatuses = []string{StudentActive, StudentInactive, StudentGraduated}
	teacherStatuses = []string{TeacherActive, TeacherOnLeave, TeacherInactive}
)

// Guardian is a parent or guardian of a student. Email and Phone are empty
// in what a teacher receives.
type Guardian struct {
	Name     string `json:"name"`
	Relation string `json:"relation"`
	Email    string `json:"email,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

// Student is one student record. ClassIDs is the only place where enrollment
// is stored; class sizes are counted from it.
type Student struct {
	ID         string     `json:"id"`
	FirstName  string     `json:"firstName"`
	LastName   string     `json:"lastName"`
	Grade      string     `json:"grade"`
	Status     string     `json:"status"`
	Guardians  []Guardian `json:"guardians"`
	ClassIDs   []string   `json:"classIds"`
	Notes      string     `json:"notes,omitempty"`
	EnrolledAt time.Time  `json:"enrolledAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

func (s Student) clone() Student {
	s.Guardians = cloneList(s.Guardians)
	s.ClassIDs = cloneList(s.ClassIDs)
	return s
}

// Teacher is one entry in the faculty directory.
type Teacher struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone,omitempty"`
	Subjects  []string  `json:"subjects"`
	Status    string    `json:"status"`
	Bio       string    `json:"bio,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (t Teacher) clone() Teacher {
	t.Subjects = cloneList(t.Subjects)
	return t
}

// Class is one class section. Enrolled is counted when the class is read.
type Class struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Subject   string    `json:"subject"`
	Grade     string    `json:"grade"`
	TeacherID string    `json:"teacherId"`
	Room      string    `json:"room"`
	Schedule  string    `json:"schedule"`
	Capacity  int       `json:"capacity"`
	Enrolled  int       `json:"enrolled"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Activity is one line in the history of a lead. The server writes it.
type Activity struct {
	At    time.Time `json:"at"`
	Actor string    `json:"actor"`
	Note  string    `json:"note"`
}

// Lead is one family in the admissions pipeline.
type Lead struct {
	ID            string     `json:"id"`
	StudentName   string     `json:"studentName"`
	GradeApplying string     `json:"gradeApplying"`
	GuardianName  string     `json:"guardianName"`
	Email         string     `json:"email"`
	Phone         string     `json:"phone"`
	Source        string     `json:"source"`
	Stage         string     `json:"stage"`
	Notes         string     `json:"notes"`
	Activities    []Activity `json:"activities"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

func (l Lead) clone() Lead {
	l.Activities = cloneList(l.Activities)
	return l
}

// Resource is one entry in the shared resource library. An empty TeacherID
// means that it belongs to the school and not to one teacher.
type Resource struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Subject     string    `json:"subject"`
	Grade       string    `json:"grade"`
	Type        string    `json:"type"`
	URL         string    `json:"url"`
	Tags        []string  `json:"tags"`
	TeacherID   string    `json:"teacherId"`
	CanEdit     bool      `json:"canEdit"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (r Resource) clone() Resource {
	r.Tags = cloneList(r.Tags)
	return r
}

// cloneList copies a list, and turns nil into an empty list so that the JSON
// is [] and never null.
func cloneList[T any](in []T) []T {
	return append(make([]T, 0, len(in)), in...)
}
