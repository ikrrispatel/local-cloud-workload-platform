package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCLI(t *testing.T) {
	t.Setenv("KS_HOME", t.TempDir())
	if run([]string{"init"}) != nil || run([]string{"init"}) == nil {
		t.Fatal("exclusive token")
	}
	if f, e := os.Stat(filepath.Join(os.Getenv("KS_HOME"), "token")); e != nil || f.Mode().Perm() != 0600 {
		t.Fatal("token permissions")
	}
	if run([]string{"validate", "examples/demo.json"}) != nil {
		t.Fatal("spec")
	}
	if run([]string{"delete", "../bad"}) == nil {
		t.Fatal("invalid")
	}
}
