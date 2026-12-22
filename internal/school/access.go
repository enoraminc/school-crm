package school

import "slices"

// Role is what a signed-in person does at the school.
type Role string

const (
	RoleAdmin   Role = "admin"
	RoleOffice  Role = "office"
	RoleTeacher Role = "teacher"
)

// Caller is the person who is asking. TeacherID links a teacher's sign-in to
// a record in the faculty directory; it is empty for everyone else.
type Caller struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Role      Role   `json:"role"`
	TeacherID string `json:"teacherId,omitempty"`
}

// Permission names one thing that a role may be allowed to do.
type Permission string

const (
	ReadAllStudents   Permission = "students.read.all"
	ReadOwnStudents   Permission = "students.read.own"
	WriteStudents     Permission = "students.write"
	DeleteStudents    Permission = "students.delete"
	ReadLeads         Permission = "leads.read"
	WriteLeads        Permission = "leads.write"
	DeleteLeads       Permission = "leads.delete"
	ReadDirectory     Permission = "directory.read"
	WriteClasses      Permission = "classes.write"
	DeleteClasses     Permission = "classes.delete"
	WriteTeachers     Permission = "teachers.write"
	ReadResources     Permission = "resources.read"
	WriteOwnResources Permission = "resources.write.own"
	WriteAllResources Permission = "resources.write.all"
)

// Rule is one row of the access table.
type Rule struct {
	Permission Permission
	Means      string
	Roles      []Role
}

// Rules is the whole access policy. What is not listed is refused, and so is
// a role that is not listed. The table in README.md is checked against it.
var Rules = []Rule{
	{ReadAllStudents, "Read every student, with guardian contacts and office notes", []Role{RoleAdmin, RoleOffice}},
	{ReadOwnStudents, "Read the students in their own classes, without guardian contacts or office notes", []Role{RoleTeacher}},
	{WriteStudents, "Add and change students, and choose their classes", []Role{RoleAdmin, RoleOffice}},
	{DeleteStudents, "Delete students", []Role{RoleAdmin}},
	{ReadLeads, "Read the admissions pipeline", []Role{RoleAdmin, RoleOffice}},
	{WriteLeads, "Add leads, change them and move them between stages", []Role{RoleAdmin, RoleOffice}},
	{DeleteLeads, "Delete leads", []Role{RoleAdmin}},
	{ReadDirectory, "Read the faculty directory and the class list", []Role{RoleAdmin, RoleOffice, RoleTeacher}},
	{WriteClasses, "Add and change classes, and choose their teacher", []Role{RoleAdmin, RoleOffice}},
	{DeleteClasses, "Delete classes", []Role{RoleAdmin}},
	{WriteTeachers, "Add, change and delete teachers", []Role{RoleAdmin}},
	{ReadResources, "Read the resource library", []Role{RoleAdmin, RoleOffice, RoleTeacher}},
	{WriteOwnResources, "Add resources, and change or delete their own", []Role{RoleTeacher}},
	{WriteAllResources, "Add, change and delete any resource", []Role{RoleAdmin}},
}

// Can reports whether the policy gives this caller a permission.
func (c Caller) Can(p Permission) bool {
	for _, rule := range Rules {
		if rule.Permission == p {
			return slices.Contains(rule.Roles, c.Role)
		}
	}
	return false
}

// Permissions lists what this caller may do now. The web app uses it to
// choose which buttons to draw; the server checks every request again.
func (r *Records) Permissions(c Caller) []Permission {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []Permission{}
	for _, rule := range Rules {
		if rule.Permission == WriteOwnResources && !r.workingTeacher(c) {
			continue
		}
		if slices.Contains(rule.Roles, c.Role) {
			out = append(out, rule.Permission)
		}
	}
	return out
}

func (c Caller) require(p Permission) error {
	if !c.Can(p) {
		return ErrForbidden
	}
	return nil
}

// studentFor is the only way a student leaves this package. It returns what
// this caller may see of the record, and false when the caller may not even
// learn that the student exists.
//
// Search, filters, counts and the dashboard all run on what it returns, so
// none of them can be used to guess at a hidden field.
func (r *Records) studentFor(c Caller, s Student) (Student, bool) {
	if c.Can(ReadAllStudents) {
		return s.clone(), true
	}
	if !c.Can(ReadOwnStudents) || !r.teaches(c, s) {
		return Student{}, false
	}
	s = s.clone()
	s.Notes = ""
	for i := range s.Guardians {
		s.Guardians[i].Email = ""
		s.Guardians[i].Phone = ""
	}
	return s, true
}

// teaches reports whether the student is in a class of this teacher.
func (r *Records) teaches(c Caller, s Student) bool {
	if !r.workingTeacher(c) {
		return false
	}
	return slices.ContainsFunc(s.ClassIDs, func(id string) bool {
		class, ok := r.classes[id]
		return ok && class.TeacherID == c.TeacherID
	})
}

// workingTeacher reports whether the caller is linked to a teacher who is
// working now. A teacher who is on leave or has left keeps no access to
// students, even when the class still carries their name.
//
// The check for an empty TeacherID is only a second lock: no teacher has an
// empty id, so the lookup refuses it too.
func (r *Records) workingTeacher(c Caller) bool {
	if c.Role != RoleTeacher || c.TeacherID == "" {
		return false
	}
	t, ok := r.teachers[c.TeacherID]
	return ok && t.Status == TeacherActive
}

// mayEditResource reports whether the caller may change this resource.
func (r *Records) mayEditResource(c Caller, res Resource) bool {
	if c.Can(WriteAllResources) {
		return true
	}
	return c.Can(WriteOwnResources) && r.workingTeacher(c) && res.TeacherID == c.TeacherID
}
