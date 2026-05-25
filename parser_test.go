package main

import (
	"path/filepath"
	"testing"
)

func TestParseFile(t *testing.T) {
	path := filepath.Join("testdata", "config1.dat")

	got, err := parseFile(path)
	if err != nil {
		t.Fatalf("parseFile returned error: %v", err)
	}
	t.Logf("No. of lines: %d", len(got))
	// for menu, param := range got {
	// 	t.Logf("Menu: %s Param: %s", menu, param)
	// }
}
