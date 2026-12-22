package school

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// In every input type below, a field that is nil was not sent. On a change
// it keeps its stored value, so a form that does not show a field cannot
// erase it.
//
// Links between records go further, because a client may know only a part of
// the other list. A class or a teacher is taken off only when the request
// says so, never because it was left out.

// ─── Students ───────────────────────────────────────────────────────

// StudentQuery filters the student list.
type StudentQuery struct {
	Paging
	Text, Grade, Status, ClassID string
}

// StudentInput adds or changes a student. There is no field for the whole
// list of classes: see the note above.
type StudentInput struct {
	FirstName      *string     `json:"firstName"`
	LastName       *string     `json:"lastName"`
	Grade          *string     `json:"grade"`
	Status         *string     `json:"status"`
	Guardians      *[]Guardian `json:"guardians"`
	AddClassIDs    []string    `json:"addClassIds"`
	RemoveClassIDs []string    `json:"removeClassIds"`
	Notes          *string     `json:"notes"`
}

// Students lists the students that the caller may see, by last name.
func (r *Records) Students(c Caller, q StudentQuery) (Page[Student], error) {
	if !c.Can(ReadAllStudents) && !c.Can(ReadOwnStudents) {
		return Page[Student]{}, ErrForbidden
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return paginate(r.visibleStudents(c, q), q.Paging), nil
}

func (r *Records) visibleStudents(c Caller, q StudentQuery) []Student {
	out := []Student{}
	for _, stored := range r.students {
		s, ok := r.studentFor(c, stored)
		if !ok ||
			q.Grade != "" && s.Grade != q.Grade ||
			q.Status != "" && s.Status != q.Status ||
			q.ClassID != "" && !slices.Contains(s.ClassIDs, q.ClassID) {
			continue
		}
		texts := []string{s.FirstName + " " + s.LastName}
		for _, g := range s.Guardians {
			texts = append(texts, g.Name, g.Email, g.Phone)
		}
		if matches(q.Text, texts...) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b Student) int {
		return cmp.Or(cmp.Compare(a.LastName, b.LastName), cmp.Compare(a.FirstName, b.FirstName), cmp.Compare(a.ID, b.ID))
	})
	return out
}

// Student returns one student. A student that the caller may not see gives
// the same answer as one that does not exist.
func (r *Records) Student(c Caller, id string) (Student, error) {
	if !c.Can(ReadAllStudents) && !c.Can(ReadOwnStudents) {
		return Student{}, ErrForbidden
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if stored, ok := r.students[id]; ok {
		if s, ok := r.studentFor(c, stored); ok {
			return s, nil
		}
	}
	return Student{}, ErrNotFound
}

// SaveStudent changes the student with this id, or adds one when id is empty.
func (r *Records) SaveStudent(c Caller, id string, in StudentInput) (Student, error) {
	if err := c.require(WriteStudents); err != nil {
		return Student{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	s := Student{ID: newID("stu"), Status: StudentActive, EnrolledAt: now}
	if id != "" {
		stored, ok := r.students[id]
		if !ok {
			return Student{}, ErrNotFound
		}
		s = stored
	}
	setText(&s.FirstName, in.FirstName)
	setText(&s.LastName, in.LastName)
	set(&s.Grade, in.Grade)
	set(&s.Status, in.Status)
	set(&s.Guardians, in.Guardians)
	setText(&s.Notes, in.Notes)
	s = s.clone()
	if err := cmp.Or(
		required("First name", s.FirstName), atMost(shortText, "First name", s.FirstName),
		required("Last name", s.LastName), atMost(shortText, "Last name", s.LastName),
		oneOf("Grade", s.Grade, Grades), oneOf("Status", s.Status, studentStatuses),
		atMost(longText, "Notes", s.Notes),
		checkGuardians(s.Guardians), r.changeClasses(&s, in.AddClassIDs, in.RemoveClassIDs),
	); err != nil {
		return Student{}, err
	}
	s.UpdatedAt = now
	r.students[s.ID] = s
	out, _ := r.studentFor(c, s)
	return out, nil
}

func checkGuardians(guardians []Guardian) error {
	if len(guardians) > maxItems {
		return invalid("A student can have at most %d guardians", maxItems)
	}
	for i := range guardians {
		g := &guardians[i]
		g.Name, g.Relation = strings.TrimSpace(g.Name), strings.TrimSpace(g.Relation)
		g.Email, g.Phone = strings.TrimSpace(g.Email), strings.TrimSpace(g.Phone)
		if err := cmp.Or(
			required("Guardian name", g.Name), atMost(shortText, "Guardian name", g.Name),
			atMost(shortText, "Guardian relation", g.Relation), atMost(shortText, "Guardian phone", g.Phone),
			emailOrEmpty("Guardian email", g.Email),
		); err != nil {
			return err
		}
	}
	return nil
}

// changeClasses takes the student off some classes and puts them in others.
// A class that already is as asked stays so: two people may do the same
// thing at the same time. A new class must exist and have a free place.
func (r *Records) changeClasses(s *Student, add, remove []string) error {
	for _, id := range add {
		if slices.Contains(remove, id) {
			return invalid("Class %q cannot be both added and removed", id)
		}
	}
	s.ClassIDs = slices.DeleteFunc(s.ClassIDs, func(id string) bool { return slices.Contains(remove, id) })
	for _, id := range add {
		class, ok := r.classes[id]
		if !ok {
			return invalid("There is no class with id %q", id)
		}
		if slices.Contains(s.ClassIDs, id) {
			continue
		}
		if r.enrolled(id) >= class.Capacity {
			return ConflictError(class.Name + " is full")
		}
		s.ClassIDs = append(s.ClassIDs, id)
	}
	return nil
}

// DeleteStudent removes a student record for good.
func (r *Records) DeleteStudent(c Caller, id string) error {
	if err := c.require(DeleteStudents); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return remove(r.students, id)
}

func remove[T any](from map[string]T, id string) error {
	if _, ok := from[id]; !ok {
		return ErrNotFound
	}
	delete(from, id)
	return nil
}

// ─── Teachers ───────────────────────────────────────────────────────

// TeacherInput adds or changes a teacher.
type TeacherInput struct {
	Name     *string   `json:"name"`
	Email    *string   `json:"email"`
	Phone    *string   `json:"phone"`
	Subjects *[]string `json:"subjects"`
	Status   *string   `json:"status"`
	Bio      *string   `json:"bio"`
}

// Teachers lists the faculty directory by name.
func (r *Records) Teachers(c Caller, text string, p Paging) (Page[Teacher], error) {
	if err := c.require(ReadDirectory); err != nil {
		return Page[Teacher]{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []Teacher{}
	for _, t := range r.teachers {
		if matches(text, append([]string{t.Name, t.Email}, t.Subjects...)...) {
			out = append(out, t.clone())
		}
	}
	slices.SortFunc(out, func(a, b Teacher) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return paginate(out, p), nil
}

// SaveTeacher changes the teacher with this id, or adds one when id is empty.
func (r *Records) SaveTeacher(c Caller, id string, in TeacherInput) (Teacher, error) {
	if err := c.require(WriteTeachers); err != nil {
		return Teacher{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	t := Teacher{ID: newID("tch"), Status: TeacherActive}
	if id != "" {
		stored, ok := r.teachers[id]
		if !ok {
			return Teacher{}, ErrNotFound
		}
		t = stored
	}
	setText(&t.Name, in.Name)
	setText(&t.Email, in.Email)
	setText(&t.Phone, in.Phone)
	set(&t.Subjects, in.Subjects)
	set(&t.Status, in.Status)
	setText(&t.Bio, in.Bio)
	subjects, err := words("Subjects", t.Subjects)
	if err := cmp.Or(err,
		required("Name", t.Name), atMost(shortText, "Name", t.Name),
		required("Email", t.Email), emailOrEmpty("Email", t.Email),
		atMost(shortText, "Phone", t.Phone), atMost(longText, "Bio", t.Bio),
		oneOf("Status", t.Status, teacherStatuses),
	); err != nil {
		return Teacher{}, err
	}
	t.Subjects = subjects
	t.UpdatedAt = time.Now().UTC()
	r.teachers[t.ID] = t
	return t.clone(), nil
}

// DeleteTeacher removes a teacher who has no classes. Their resources stay
// in the library and belong to the school from then on.
func (r *Records) DeleteTeacher(c Caller, id string) error {
	if err := c.require(WriteTeachers); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, class := range r.classes {
		if class.TeacherID == id {
			return ConflictError("This teacher still has classes. Give the classes to someone else first.")
		}
	}
	if err := remove(r.teachers, id); err != nil {
		return err
	}
	for key, res := range r.resources {
		if res.TeacherID == id {
			res.TeacherID = ""
			r.resources[key] = res
		}
	}
	return nil
}

// ─── Classes ────────────────────────────────────────────────────────

// ClassInput adds or changes a class. An empty TeacherID is refused, because
// it is what a form sends when it could not show the teacher. RemoveTeacher
// leaves the class without one.
type ClassInput struct {
	Name          *string `json:"name"`
	Subject       *string `json:"subject"`
	Grade         *string `json:"grade"`
	TeacherID     *string `json:"teacherId"`
	RemoveTeacher bool    `json:"removeTeacher"`
	Room          *string `json:"room"`
	Schedule      *string `json:"schedule"`
	Capacity      *int    `json:"capacity"`
}

const maxCapacity = 500

func (r *Records) enrolled(classID string) int {
	n := 0
	for _, s := range r.students {
		if slices.Contains(s.ClassIDs, classID) {
			n++
		}
	}
	return n
}

// Classes lists class sections by name. It gives a head count and never the
// names; Students with a ClassID gives the part of the roll the caller may see.
func (r *Records) Classes(c Caller, text string, p Paging) (Page[Class], error) {
	if err := c.require(ReadDirectory); err != nil {
		return Page[Class]{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []Class{}
	for _, class := range r.classes {
		if matches(text, class.Name, class.Subject) {
			class.Enrolled = r.enrolled(class.ID)
			out = append(out, class)
		}
	}
	slices.SortFunc(out, func(a, b Class) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return paginate(out, p), nil
}

// SaveClass changes the class with this id, or adds one when id is empty.
func (r *Records) SaveClass(c Caller, id string, in ClassInput) (Class, error) {
	if err := c.require(WriteClasses); err != nil {
		return Class{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	class := Class{ID: newID("cls"), Capacity: 25}
	if id != "" {
		stored, ok := r.classes[id]
		if !ok {
			return Class{}, ErrNotFound
		}
		class = stored
	}
	setText(&class.Name, in.Name)
	setText(&class.Subject, in.Subject)
	set(&class.Grade, in.Grade)
	setText(&class.Room, in.Room)
	setText(&class.Schedule, in.Schedule)
	set(&class.Capacity, in.Capacity)
	class.Enrolled = r.enrolled(class.ID)
	if err := cmp.Or(
		required("Name", class.Name), atMost(shortText, "Name", class.Name),
		atMost(shortText, "Subject", class.Subject), oneOf("Grade", class.Grade, Grades),
		atMost(shortText, "Room", class.Room), atMost(shortText, "Schedule", class.Schedule),
	); err != nil {
		return Class{}, err
	}
	if err := r.changeTeacher(&class, in.TeacherID, in.RemoveTeacher); err != nil {
		return Class{}, err
	}
	if class.Capacity < 1 || class.Capacity > maxCapacity {
		return Class{}, invalid("Capacity must be from 1 to %d", maxCapacity)
	}
	if class.Capacity < class.Enrolled {
		return Class{}, ConflictError(fmt.Sprintf("%d students are enrolled, so capacity cannot be %d", class.Enrolled, class.Capacity))
	}
	class.UpdatedAt = time.Now().UTC()
	r.classes[class.ID] = class
	return class, nil
}

func (r *Records) changeTeacher(class *Class, id *string, removeTeacher bool) error {
	switch {
	case id != nil && removeTeacher:
		return invalid("Choose a teacher or remove the teacher, not both")
	case removeTeacher:
		class.TeacherID = ""
	case id != nil && *id == "":
		return invalid("The teacher is empty. To leave the class without a teacher, send removeTeacher")
	case id != nil:
		if _, ok := r.teachers[*id]; !ok {
			return invalid("There is no teacher with id %q", *id)
		}
		class.TeacherID = *id
	}
	return nil
}

// DeleteClass removes a class and takes its students off the roll.
func (r *Records) DeleteClass(c Caller, id string) error {
	if err := c.require(DeleteClasses); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := remove(r.classes, id); err != nil {
		return err
	}
	for key, s := range r.students {
		if slices.Contains(s.ClassIDs, id) {
			s = s.clone()
			s.ClassIDs = slices.DeleteFunc(s.ClassIDs, func(have string) bool { return have == id })
			r.students[key] = s
		}
	}
	return nil
}

// ─── Admissions ─────────────────────────────────────────────────────

// LeadInput adds or changes a lead. The stage is not here on purpose: it
// changes only through MoveLead, which writes the history.
type LeadInput struct {
	StudentName   *string `json:"studentName"`
	GradeApplying *string `json:"gradeApplying"`
	GuardianName  *string `json:"guardianName"`
	Email         *string `json:"email"`
	Phone         *string `json:"phone"`
	Source        *string `json:"source"`
	Notes         *string `json:"notes"`
}

// Column is one stage of the pipeline with its leads, newest first.
type Column struct {
	Stage string `json:"stage"`
	Leads []Lead `json:"leads"`
}

// Pipeline returns every stage in funnel order, also the empty ones.
func (r *Records) Pipeline(c Caller) ([]Column, error) {
	if err := c.require(ReadLeads); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := r.leadsNewestFirst()
	columns := make([]Column, len(Stages))
	for i, stage := range Stages {
		columns[i] = Column{Stage: stage, Leads: []Lead{}}
		for _, l := range all {
			if l.Stage == stage {
				columns[i].Leads = append(columns[i].Leads, l)
			}
		}
	}
	return columns, nil
}

func (r *Records) leadsNewestFirst() []Lead {
	out := []Lead{}
	for _, l := range r.leads {
		out = append(out, l.clone())
	}
	slices.SortFunc(out, func(a, b Lead) int { return newestFirst(a.CreatedAt, b.CreatedAt, a.ID, b.ID) })
	return out
}

// SaveLead changes the lead with this id, or adds one when id is empty.
func (r *Records) SaveLead(c Caller, id string, in LeadInput) (Lead, error) {
	if err := c.require(WriteLeads); err != nil {
		return Lead{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	l := Lead{
		ID: newID("lead"), Stage: StageInquiry, CreatedAt: now,
		Activities: []Activity{{At: now, Actor: c.Name, Note: "Lead created"}},
	}
	if id != "" {
		stored, ok := r.leads[id]
		if !ok {
			return Lead{}, ErrNotFound
		}
		l = stored.clone()
	}
	setText(&l.StudentName, in.StudentName)
	set(&l.GradeApplying, in.GradeApplying)
	setText(&l.GuardianName, in.GuardianName)
	setText(&l.Email, in.Email)
	setText(&l.Phone, in.Phone)
	setText(&l.Source, in.Source)
	setText(&l.Notes, in.Notes)
	if err := cmp.Or(
		required("Student name", l.StudentName), atMost(shortText, "Student name", l.StudentName),
		required("Guardian name", l.GuardianName), atMost(shortText, "Guardian name", l.GuardianName),
		oneOf("Grade", l.GradeApplying, Grades), emailOrEmpty("Email", l.Email),
		atMost(shortText, "Phone", l.Phone), atMost(shortText, "Source", l.Source),
		atMost(longText, "Notes", l.Notes),
	); err != nil {
		return Lead{}, err
	}
	l.UpdatedAt = now
	r.leads[l.ID] = l
	return l.clone(), nil
}

// MoveLead moves a lead to another stage and adds a line to its history.
func (r *Records) MoveLead(c Caller, id, stage, note string) (Lead, error) {
	if err := c.require(WriteLeads); err != nil {
		return Lead{}, err
	}
	note = strings.TrimSpace(note)
	if err := cmp.Or(oneOf("Stage", stage, Stages), atMost(longText, "Note", note)); err != nil {
		return Lead{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	l, ok := r.leads[id]
	if !ok {
		return Lead{}, ErrNotFound
	}
	if l.Stage == stage {
		return l.clone(), nil
	}
	line := "Moved from " + l.Stage + " to " + stage
	if note != "" {
		line += ": " + note
	}
	l = l.clone()
	l.Stage, l.UpdatedAt = stage, time.Now().UTC()
	l.Activities = append(l.Activities, Activity{At: l.UpdatedAt, Actor: c.Name, Note: line})
	r.leads[id] = l
	return l.clone(), nil
}

// DeleteLead removes a lead and its history for good.
func (r *Records) DeleteLead(c Caller, id string) error {
	if err := c.require(DeleteLeads); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return remove(r.leads, id)
}

// ─── Resource library ───────────────────────────────────────────────

// ResourceInput adds or changes a resource. The owner is not here on
// purpose: it is always the teacher who added it.
type ResourceInput struct {
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	Subject     *string   `json:"subject"`
	Grade       *string   `json:"grade"`
	Type        *string   `json:"type"`
	URL         *string   `json:"url"`
	Tags        *[]string `json:"tags"`
}

// Resources lists the library, newest first.
func (r *Records) Resources(c Caller, text, kind string, p Paging) (Page[Resource], error) {
	if err := c.require(ReadResources); err != nil {
		return Page[Resource]{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []Resource{}
	for _, res := range r.resourcesNewestFirst(c) {
		if (kind == "" || res.Type == kind) &&
			matches(text, append([]string{res.Title, res.Description, res.Subject}, res.Tags...)...) {
			out = append(out, res)
		}
	}
	return paginate(out, p), nil
}

func (r *Records) resourcesNewestFirst(c Caller) []Resource {
	out := []Resource{}
	for _, res := range r.resources {
		res = res.clone()
		res.CanEdit = r.mayEditResource(c, res)
		out = append(out, res)
	}
	slices.SortFunc(out, func(a, b Resource) int { return newestFirst(a.CreatedAt, b.CreatedAt, a.ID, b.ID) })
	return out
}

// SaveResource changes the resource with this id, or adds one when id is
// empty. A teacher can change only what they added.
func (r *Records) SaveResource(c Caller, id string, in ResourceInput) (Resource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	res := Resource{ID: newID("res"), Type: "link", TeacherID: c.TeacherID, CreatedAt: now}
	stored, ok := r.resources[id]
	if ok {
		res = stored
	}
	// The permission comes before "not found", so a caller who may write
	// nothing learns nothing.
	if !c.Can(WriteAllResources) && !c.Can(WriteOwnResources) {
		return Resource{}, ErrForbidden
	}
	if id != "" && !ok {
		return Resource{}, ErrNotFound
	}
	if !r.mayEditResource(c, res) {
		return Resource{}, ErrForbidden
	}
	setText(&res.Title, in.Title)
	setText(&res.Description, in.Description)
	setText(&res.Subject, in.Subject)
	set(&res.Grade, in.Grade)
	set(&res.Type, in.Type)
	setText(&res.URL, in.URL)
	set(&res.Tags, in.Tags)
	tags, err := words("Tags", res.Tags)
	if err := cmp.Or(err,
		required("Title", res.Title), atMost(shortText, "Title", res.Title),
		atMost(longText, "Description", res.Description), atMost(shortText, "Subject", res.Subject),
		oneOf("Grade", res.Grade, Grades), oneOf("Type", res.Type, ResourceTypes),
		atMost(longText, "Link", res.URL), webLinkOrEmpty("Link", res.URL),
	); err != nil {
		return Resource{}, err
	}
	res.Tags = tags
	res.UpdatedAt = now
	r.resources[res.ID] = res
	res = res.clone()
	res.CanEdit = true
	return res, nil
}

// DeleteResource removes a resource. A teacher can delete only their own.
func (r *Records) DeleteResource(c Caller, id string) error {
	if !c.Can(WriteAllResources) && !c.Can(WriteOwnResources) {
		return ErrForbidden
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	res, ok := r.resources[id]
	if !ok {
		return ErrNotFound
	}
	if !r.mayEditResource(c, res) {
		return ErrForbidden
	}
	return remove(r.resources, id)
}

// ─── Dashboard ──────────────────────────────────────────────────────

// StageCount is the number of leads in one stage.
type StageCount struct {
	Stage string `json:"stage"`
	Count int    `json:"count"`
}

// Admissions is the part of the dashboard for people who may read leads.
type Admissions struct {
	OpenLeads   int          `json:"openLeads"`
	Stages      []StageCount `json:"stages"`
	RecentLeads []Lead       `json:"recentLeads"`
}

// Dashboard counts only what the caller may see. For a teacher, Students and
// Classes are their own, and Admissions is missing.
type Dashboard struct {
	Students        int         `json:"students"`
	Teachers        int         `json:"teachers"`
	Classes         int         `json:"classes"`
	Admissions      *Admissions `json:"admissions,omitempty"`
	RecentResources []Resource  `json:"recentResources"`
}

const recentItems = 5

// Dashboard returns the numbers for the first screen.
func (r *Records) Dashboard(c Caller) (Dashboard, error) {
	if err := cmp.Or(c.require(ReadDirectory), c.require(ReadResources)); err != nil {
		return Dashboard{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	d := Dashboard{Students: len(r.visibleStudents(c, StudentQuery{Status: StudentActive}))}
	for t := range maps.Values(r.teachers) {
		if t.Status == TeacherActive {
			d.Teachers++
		}
	}
	for class := range maps.Values(r.classes) {
		if c.Can(ReadAllStudents) || r.workingTeacher(c) && class.TeacherID == c.TeacherID {
			d.Classes++
		}
	}
	resources := r.resourcesNewestFirst(c)
	d.RecentResources = resources[:min(recentItems, len(resources))]
	if c.Can(ReadLeads) {
		leads := r.leadsNewestFirst()
		a := &Admissions{Stages: make([]StageCount, len(Stages)), RecentLeads: leads[:min(recentItems, len(leads))]}
		for i, stage := range Stages {
			a.Stages[i].Stage = stage
			for _, l := range leads {
				if l.Stage == stage {
					a.Stages[i].Count++
				}
			}
			if stage != StageEnrolled && stage != StageDeclined {
				a.OpenLeads += a.Stages[i].Count
			}
		}
		d.Admissions = a
	}
	return d, nil
}
