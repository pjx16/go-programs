package main

import (
	"strings"
	"testing"
)

func TestExecuteAdd(t *testing.T) {
	args := []string{}

	err := executeAdd(args)
	if err == nil {
		t.Errorf("executeAdd(%q) error = nil, want a usage error", args)
	}
	if !strings.Contains(err.Error(), "usage"){
		t.Errorf("executeAdd(%q) error = %q, want it to mention usage", args, err)
	}
}