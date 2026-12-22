//go:build demo

package main

import (
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/enoraminc/school-crm/internal/demo"
	"github.com/enoraminc/school-crm/internal/httpapi"
	"github.com/enoraminc/school-crm/internal/school"
)

func newHandler(addr string, web fs.FS) (http.Handler, error) {
	if !demo.IsLoopback(addr) {
		return nil, errors.New("the demo build has a sign-in without a password, so it listens on this computer only: use an address such as 127.0.0.1:8080")
	}
	slog.Warn("DEMO BUILD: sign-in without a password, invented records, nothing is saved")
	signIn := demo.NewSignIn()
	records := school.NewRecords(demo.School(time.Now()))
	return demo.ThisComputerOnly(httpapi.New(records, signIn, web, signIn.Routes)), nil
}
