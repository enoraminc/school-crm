package school

import (
	"cmp"
	"crypto/rand"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

var (
	// ErrNotFound is also what a caller gets for a student they may not see.
	ErrNotFound = errors.New("not found")
	// ErrForbidden means that the caller's role does not allow the action.
	ErrForbidden = errors.New("your role does not allow this")
)

// InvalidError says what is wrong with the input, in words for the person
// who typed it.
type InvalidError string

func (e InvalidError) Error() string { return string(e) }

// ConflictError says why a valid request cannot be done now.
type ConflictError string

func (e ConflictError) Error() string { return string(e) }

func invalid(format string, args ...any) error {
	return InvalidError(fmt.Sprintf(format, args...))
}

// Data is a set of records to start from.
type Data struct {
	Students  []Student
	Teachers  []Teacher
	Classes   []Class
	Leads     []Lead
	Resources []Resource
}

// Records keeps the records of one school in memory. One lock covers every
// map, so a rule that spans records, such as class capacity, holds when
// requests run at the same time.
type Records struct {
	mu        sync.RWMutex
	students  map[string]Student
	teachers  map[string]Teacher
	classes   map[string]Class
	leads     map[string]Lead
	resources map[string]Resource
}

// NewRecords returns records that hold a copy of data.
func NewRecords(data Data) *Records {
	r := &Records{
		students:  map[string]Student{},
		teachers:  map[string]Teacher{},
		classes:   map[string]Class{},
		leads:     map[string]Lead{},
		resources: map[string]Resource{},
	}
	for _, s := range data.Students {
		r.students[s.ID] = s.clone()
	}
	for _, t := range data.Teachers {
		r.teachers[t.ID] = t.clone()
	}
	for _, c := range data.Classes {
		r.classes[c.ID] = c
	}
	for _, l := range data.Leads {
		r.leads[l.ID] = l.clone()
	}
	for _, res := range data.Resources {
		r.resources[res.ID] = res.clone()
	}
	return r
}

func newID(prefix string) string { return prefix + "_" + strings.ToLower(rand.Text()) }

// ─── Lists ──────────────────────────────────────────────────────────

const (
	defaultLimit = 50
	maxLimit     = 100
)

// Paging asks for one page of a list. Zero values mean the first page and
// the default size.
type Paging struct{ Page, Limit int }

// Page is one page of a list. Total counts every match that the caller may
// see, not the records that were left out.
type Page[T any] struct {
	Items []T `json:"items"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

func paginate[T any](all []T, p Paging) Page[T] {
	page := max(p.Page, 1)
	limit := p.Limit
	if limit < 1 {
		limit = defaultLimit
	}
	limit = min(limit, maxLimit)
	out := Page[T]{Items: []T{}, Page: page, Limit: limit, Total: len(all)}
	// Compare before multiplying: a very large page number would overflow.
	if page-1 > len(all)/limit {
		return out
	}
	start := (page - 1) * limit
	if start < len(all) {
		out.Items = all[start:min(start+limit, len(all))]
	}
	return out
}

// matches reports whether any text contains the query, ignoring case.
func matches(query string, texts ...string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	return query == "" || slices.ContainsFunc(texts, func(t string) bool {
		return strings.Contains(strings.ToLower(t), query)
	})
}

func newestFirst(a, b time.Time, aID, bID string) int {
	return cmp.Or(b.Compare(a), cmp.Compare(aID, bID))
}

// ─── Input checks ───────────────────────────────────────────────────

const (
	shortText = 120
	longText  = 2000
	maxItems  = 20
)

// set copies a field that the request sent and leaves the others alone.
func set[T any](to *T, from *T) {
	if from != nil {
		*to = *from
	}
}

func setText(to *string, from *string) {
	if from != nil {
		*to = strings.TrimSpace(*from)
	}
}

func required(name, value string) error {
	if value == "" {
		return invalid("%s is required", name)
	}
	return nil
}

func atMost(limit int, name, value string) error {
	if len([]rune(value)) > limit {
		return invalid("%s is longer than %d characters", name, limit)
	}
	return nil
}

func oneOf(name, value string, allowed []string) error {
	if !slices.Contains(allowed, value) {
		return invalid("%s must be one of: %s", name, strings.Join(allowed, ", "))
	}
	return nil
}

func emailOrEmpty(name, value string) error {
	if value == "" {
		return nil
	}
	if a, err := mail.ParseAddress(value); err != nil || a.Address != value {
		return invalid("%s is not an email address", name)
	}
	return nil
}

// webLinkOrEmpty refuses anything that is not a plain web address. The web
// app turns this value into a link, so a javascript: address would run.
func webLinkOrEmpty(name, value string) error {
	if value == "" {
		return nil
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return invalid("%s must be a web address that starts with https:// or http://", name)
	}
	return nil
}

// words trims a list of short texts and drops the empty ones.
func words(name string, in []string) ([]string, error) {
	out := []string{}
	for _, w := range in {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		if err := atMost(shortText, name, w); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	if len(out) > maxItems {
		return nil, invalid("%s has more than %d entries", name, maxItems)
	}
	return out, nil
}
