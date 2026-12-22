//go:build !demo

package main

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"
)

// The demo sign-in has no password. This proves that a normal build does not
// contain it, so there is no setting that could turn it on.
func TestNormalBuildHasNoDemoSignIn(t *testing.T) {
	const pkg = "github.com/enoraminc/school-crm/internal/demo"
	normal, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(normal), pkg) {
		t.Error("a normal build contains the demo sign-in")
	}
	withTag, err := exec.Command("go", "list", "-tags", "demo", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(withTag), pkg) {
		t.Error("the check is broken: the demo build does not contain it either")
	}
}

func TestNormalBuildIsClosed(t *testing.T) {
	h, err := newHandler("0.0.0.0:8080", fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{
		"/api/students": http.StatusUnauthorized, "/api/session": http.StatusUnauthorized, "/api/demo/accounts": http.StatusNotFound,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", path, rec.Code, want)
		}
	}
}
