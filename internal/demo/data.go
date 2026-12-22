package demo

import (
	"time"

	"github.com/enoraminc/school-crm/internal/school"
)

// School returns an invented school. Every person, address and number in it
// is made up: the mail domains end in .example and the phone numbers are in
// the range that is reserved for fiction.
func School(now time.Time) school.Data {
	daysAgo := func(n int) time.Time { return now.UTC().AddDate(0, 0, -n) }
	data := school.Data{
		Teachers: []school.Teacher{
			{ID: "tch_amara", Name: "Amara Osei", Email: "amara.osei@school.example", Phone: "555-0101", Subjects: []string{"Mathematics", "Physics"}, Status: school.TeacherActive, Bio: "Department head, 12 years teaching STEM."},
			{ID: "tch_jonas", Name: "Jonas Keller", Email: "jonas.keller@school.example", Phone: "555-0102", Subjects: []string{"English", "Drama"}, Status: school.TeacherActive, Bio: "Runs the spring theatre program."},
			{ID: "tch_mei", Name: "Mei Lin", Email: "mei.lin@school.example", Phone: "555-0103", Subjects: []string{"Biology", "Chemistry"}, Status: school.TeacherActive, Bio: "Science fair coordinator."},
			{ID: "tch_diego", Name: "Diego Ramírez", Email: "diego.ramirez@school.example", Phone: "555-0104", Subjects: []string{"History", "Civics"}, Status: school.TeacherActive, Bio: "Model UN advisor."},
			{ID: "tch_sofia", Name: "Sofia Novak", Email: "sofia.novak@school.example", Phone: "555-0105", Subjects: []string{"Art", "Design"}, Status: school.TeacherOnLeave, Bio: "On sabbatical until fall term."},
			{ID: "tch_owen", Name: "Owen Park", Email: "owen.park@school.example", Phone: "555-0106", Subjects: []string{"Physical Education", "Health"}, Status: school.TeacherActive, Bio: "Coaches varsity track."},
		},
		Classes: []school.Class{
			{ID: "cls_alg2", Name: "Algebra II", Subject: "Mathematics", Grade: "10", TeacherID: "tch_amara", Room: "B-204", Schedule: "Mon/Wed/Fri 09:00", Capacity: 28},
			{ID: "cls_phys", Name: "Physics Foundations", Subject: "Physics", Grade: "11", TeacherID: "tch_amara", Room: "Lab 2", Schedule: "Tue/Thu 10:30", Capacity: 24},
			{ID: "cls_lit", Name: "American Literature", Subject: "English", Grade: "10", TeacherID: "tch_jonas", Room: "A-110", Schedule: "Mon/Wed 11:00", Capacity: 30},
			{ID: "cls_drama", Name: "Drama Workshop", Subject: "Drama", Grade: "9", TeacherID: "tch_jonas", Room: "Theatre", Schedule: "Fri 13:00", Capacity: 22},
			{ID: "cls_bio", Name: "Biology Honors", Subject: "Biology", Grade: "11", TeacherID: "tch_mei", Room: "Lab 1", Schedule: "Mon/Thu 08:30", Capacity: 26},
			{ID: "cls_hist", Name: "World History", Subject: "History", Grade: "9", TeacherID: "tch_diego", Room: "C-301", Schedule: "Tue/Fri 09:30", Capacity: 30},
			{ID: "cls_art", Name: "Studio Art", Subject: "Art", Grade: "12", TeacherID: "tch_sofia", Room: "Art Wing", Schedule: "Wed 14:00", Capacity: 18},
			{ID: "cls_pe", Name: "Physical Education", Subject: "Physical Education", Grade: "9", TeacherID: "tch_owen", Room: "Gym", Schedule: "Daily 15:00", Capacity: 40},
		},
		Students: []school.Student{
			{ID: "stu_liam", FirstName: "Liam", LastName: "Carter", Grade: "10", Notes: "Only his mother may collect him.", ClassIDs: []string{"cls_alg2", "cls_lit"}, Guardians: []school.Guardian{{Name: "Rachel Carter", Relation: "Mother", Email: "rachel.carter@family.example", Phone: "555-0107"}}},
			{ID: "stu_zoe", FirstName: "Zoe", LastName: "Nguyen", Grade: "10", ClassIDs: []string{"cls_alg2", "cls_lit"}, Guardians: []school.Guardian{{Name: "Thanh Nguyen", Relation: "Father", Email: "thanh.nguyen@family.example", Phone: "555-0108"}}},
			{ID: "stu_noah", FirstName: "Noah", LastName: "Kim", Grade: "11", ClassIDs: []string{"cls_phys", "cls_bio"}, Guardians: []school.Guardian{{Name: "Grace Kim", Relation: "Mother", Email: "grace.kim@family.example", Phone: "555-0109"}}},
			{ID: "stu_ava", FirstName: "Ava", LastName: "Johnson", Grade: "11", ClassIDs: []string{"cls_bio"}, Guardians: []school.Guardian{{Name: "Marcus Johnson", Relation: "Father", Email: "marcus.j@family.example", Phone: "555-0110"}, {Name: "Denise Johnson", Relation: "Mother", Email: "denise.j@family.example", Phone: "555-0111"}}},
			{ID: "stu_lucas", FirstName: "Lucas", LastName: "Marino", Grade: "9", ClassIDs: []string{"cls_hist", "cls_pe"}, Guardians: []school.Guardian{{Name: "Elena Marino", Relation: "Mother", Email: "elena.marino@family.example", Phone: "555-0112"}}},
			{ID: "stu_mia", FirstName: "Mia", LastName: "Haddad", Grade: "9", ClassIDs: []string{"cls_hist", "cls_drama"}, Guardians: []school.Guardian{{Name: "Karim Haddad", Relation: "Father", Email: "karim.haddad@family.example", Phone: "555-0113"}}},
			{ID: "stu_ethan", FirstName: "Ethan", LastName: "Brooks", Grade: "12", ClassIDs: []string{"cls_art"}, Guardians: []school.Guardian{{Name: "Sandra Brooks", Relation: "Mother", Email: "sandra.brooks@family.example", Phone: "555-0114"}}},
			{ID: "stu_ines", FirstName: "Inés", LastName: "Vargas", Grade: "12", ClassIDs: []string{"cls_art"}, Guardians: []school.Guardian{{Name: "Luisa Vargas", Relation: "Mother", Email: "luisa.vargas@family.example", Phone: "555-0115"}}},
			{ID: "stu_theo", FirstName: "Theo", LastName: "Lindqvist", Grade: "11", ClassIDs: []string{"cls_phys"}, Guardians: []school.Guardian{{Name: "Anna Lindqvist", Relation: "Mother", Email: "anna.lindqvist@family.example", Phone: "555-0116"}}},
			{ID: "stu_ruby", FirstName: "Ruby", LastName: "Adeyemi", Grade: "10", ClassIDs: []string{"cls_lit"}, Guardians: []school.Guardian{{Name: "Femi Adeyemi", Relation: "Father", Email: "femi.adeyemi@family.example", Phone: "555-0117"}}},
			{ID: "stu_jack", FirstName: "Jack", LastName: "O'Brien", Grade: "9", ClassIDs: []string{"cls_pe"}, Status: school.StudentInactive, Notes: "Family relocating; on leave this term.", Guardians: []school.Guardian{{Name: "Maeve O'Brien", Relation: "Mother", Email: "maeve.obrien@family.example", Phone: "555-0118"}}},
			{ID: "stu_hana", FirstName: "Hana", LastName: "Sato", Grade: "12", ClassIDs: []string{}, Status: school.StudentGraduated, Guardians: []school.Guardian{{Name: "Kenji Sato", Relation: "Father", Email: "kenji.sato@family.example", Phone: "555-0119"}}},
		},
		Leads: []school.Lead{
			{ID: "lead_pia", StudentName: "Pia Mehta", GradeApplying: "9", GuardianName: "Ravi Mehta", Email: "ravi.mehta@family.example", Phone: "555-0120", Source: "Website", Stage: school.StageInquiry, Notes: "Asked about STEM electives."},
			{ID: "lead_sam", StudentName: "Sam Whitfield", GradeApplying: "10", GuardianName: "Joanna Whitfield", Email: "jo.whitfield@family.example", Phone: "555-0121", Source: "Referral", Stage: school.StageInquiry, Notes: "Referred by the Carter family."},
			{ID: "lead_nora", StudentName: "Nora Eriksen", GradeApplying: "9", GuardianName: "Lars Eriksen", Email: "lars.eriksen@family.example", Phone: "555-0122", Source: "Open House", Stage: school.StageTour, Notes: "Tour booked for next Tuesday."},
			{ID: "lead_kofi", StudentName: "Kofi Mensah", GradeApplying: "11", GuardianName: "Abena Mensah", Email: "abena.mensah@family.example", Phone: "555-0123", Source: "Website", Stage: school.StageTour, Notes: "Interested in the physics track."},
			{ID: "lead_lea", StudentName: "Léa Dubois", GradeApplying: "10", GuardianName: "Claire Dubois", Email: "claire.dubois@family.example", Phone: "555-0124", Source: "Social media", Stage: school.StageApplication, Notes: "Application submitted; transcripts pending."},
			{ID: "lead_omar", StudentName: "Omar Haddad", GradeApplying: "9", GuardianName: "Karim Haddad", Email: "karim.haddad@family.example", Phone: "555-0113", Source: "Sibling", Stage: school.StageApplication, Notes: "Mia Haddad's younger brother."},
			{ID: "lead_isla", StudentName: "Isla MacGregor", GradeApplying: "12", GuardianName: "Fiona MacGregor", Email: "fiona.macgregor@family.example", Phone: "555-0126", Source: "Referral", Stage: school.StageReview, Notes: "Committee review on Friday."},
			{ID: "lead_arjun", StudentName: "Arjun Patel", GradeApplying: "10", GuardianName: "Nisha Patel", Email: "nisha.patel@family.example", Phone: "555-0127", Source: "Open House", Stage: school.StageEnrolled, Notes: "Enrolled for fall term."},
			{ID: "lead_emma", StudentName: "Emma Costa", GradeApplying: "11", GuardianName: "Paulo Costa", Email: "paulo.costa@family.example", Phone: "555-0128", Source: "Website", Stage: school.StageEnrolled, Notes: "Deposit received."},
			{ID: "lead_finn", StudentName: "Finn Bauer", GradeApplying: "9", GuardianName: "Greta Bauer", Email: "greta.bauer@family.example", Phone: "555-0129", Source: "Website", Stage: school.StageDeclined, Notes: "Chose a school closer to home."},
		},
		Resources: []school.Resource{
			{ID: "res_quad", Title: "Quadratic Functions Unit Plan", Description: "Three-week unit plan covering vertex form, factoring, and word problems.", Subject: "Mathematics", Grade: "10", Type: "lesson-plan", URL: "https://library.example/quadratics-unit", Tags: []string{"algebra", "unit-plan"}, TeacherID: "tch_amara"},
			{ID: "res_lab_density", Title: "Density Lab Worksheet", Description: "Hands-on lab with answer key for measuring density of irregular solids.", Subject: "Physics", Grade: "11", Type: "worksheet", URL: "https://library.example/density-lab", Tags: []string{"lab", "measurement"}, TeacherID: "tch_amara"},
			{ID: "res_gatsby", Title: "Gatsby Discussion Guide", Description: "Socratic seminar questions for The Great Gatsby, chapters 1–5.", Subject: "English", Grade: "10", Type: "lesson-plan", URL: "https://library.example/gatsby-guide", Tags: []string{"literature", "seminar"}, TeacherID: "tch_jonas"},
			{ID: "res_improv", Title: "Improv Warmups Video Series", Description: "Ten 5-minute warmup games for drama class.", Subject: "Drama", Grade: "9", Type: "video", URL: "https://library.example/improv-warmups", Tags: []string{"drama", "warmup"}, TeacherID: "tch_jonas"},
			{ID: "res_cells", Title: "Cell Division Interactive", Description: "Browser-based mitosis/meiosis simulator with worksheet.", Subject: "Biology", Grade: "11", Type: "link", URL: "https://library.example/cell-division", Tags: []string{"interactive", "mitosis"}, TeacherID: "tch_mei"},
			{ID: "res_chem_quiz", Title: "Stoichiometry Quiz Bank", Description: "40 auto-gradable questions, three difficulty tiers.", Subject: "Chemistry", Grade: "11", Type: "assessment", URL: "https://library.example/stoich-quiz", Tags: []string{"quiz", "stoichiometry"}, TeacherID: "tch_mei"},
			{ID: "res_coldwar", Title: "Cold War Primary Sources", Description: "Curated set of 12 primary documents with analysis prompts.", Subject: "History", Grade: "9", Type: "lesson-plan", URL: "https://library.example/coldwar-sources", Tags: []string{"primary-sources", "cold-war"}, TeacherID: "tch_diego"},
			{ID: "res_debate", Title: "Civics Debate Rubric", Description: "Scoring rubric and prep sheet for structured classroom debates.", Subject: "Civics", Grade: "9", Type: "worksheet", URL: "https://library.example/debate-rubric", Tags: []string{"debate", "rubric"}, TeacherID: "tch_diego"},
			{ID: "res_color", Title: "Color Theory Slides", Description: "Slide deck introducing color harmony with studio exercises.", Subject: "Art", Grade: "12", Type: "lesson-plan", URL: "https://library.example/color-theory", Tags: []string{"studio", "color"}, TeacherID: "tch_sofia"},
			{ID: "res_fitness", Title: "Fitness Circuit Cards", Description: "Printable station cards for a 10-station fitness circuit.", Subject: "Physical Education", Grade: "9", Type: "worksheet", URL: "https://library.example/fitness-circuit", Tags: []string{"circuit", "printable"}, TeacherID: "tch_owen"},
			{ID: "res_nutrition", Title: "Nutrition Myths Video", Description: "12-minute myth-busting video with discussion questions.", Subject: "Health", Grade: "9", Type: "video", URL: "https://library.example/nutrition-myths", Tags: []string{"nutrition", "discussion"}, TeacherID: "tch_owen"},
			{ID: "res_exam_alg", Title: "Algebra II Midterm (Editable)", Description: "Editable midterm exam with answer key and grading guide.", Subject: "Mathematics", Grade: "10", Type: "assessment", URL: "https://library.example/alg2-midterm", Tags: []string{"exam", "algebra"}, TeacherID: "tch_amara"},
		},
	}
	for i := range data.Teachers {
		data.Teachers[i].UpdatedAt = daysAgo(60 - i)
	}
	for i := range data.Classes {
		data.Classes[i].UpdatedAt = daysAgo(55 - i)
	}
	for i := range data.Students {
		s := &data.Students[i]
		if s.Status == "" {
			s.Status = school.StudentActive
		}
		s.EnrolledAt, s.UpdatedAt = daysAgo(400-i*10), daysAgo(50-i)
	}
	for i := range data.Leads {
		l := &data.Leads[i]
		l.CreatedAt, l.UpdatedAt = daysAgo(1+i*2), daysAgo(1+i*2)
		l.Activities = []school.Activity{{At: l.CreatedAt, Actor: "Robin Thorne", Note: "Lead created"}}
	}
	for i := range data.Resources {
		data.Resources[i].CreatedAt, data.Resources[i].UpdatedAt = daysAgo(2+i*3), daysAgo(2+i*3)
	}
	return data
}
