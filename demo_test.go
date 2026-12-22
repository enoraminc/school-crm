//go:build demo

package main

import (
	"testing"
	"testing/fstest"
)

func TestDemoBuildListensOnThisComputerOnly(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:8080": true, "localhost:8080": true, "[::1]:8080": true,
		":8080": false, "0.0.0.0:8080": false, "192.0.2.1:8080": false,
	} {
		if _, err := newHandler(addr, fstest.MapFS{}); (err == nil) != ok {
			t.Errorf("%s: %v", addr, err)
		}
	}
}
