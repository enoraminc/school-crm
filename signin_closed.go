//go:build !demo

package main

import (
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/enoraminc/school-crm/internal/httpapi"
	"github.com/enoraminc/school-crm/internal/school"
)

// newHandler starts empty and closed. To use this for real, give it an
// httpapi.Authenticator that checks your own sign-in, and a durable store.
func newHandler(_ string, web fs.FS) (http.Handler, error) {
	slog.Warn("this build has no sign-in, so it refuses every request for a record; build with -tags demo to try it")
	return httpapi.New(school.NewRecords(school.Data{}), httpapi.Closed{}, web, nil), nil
}
