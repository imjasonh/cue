package cue_test

import (
	"path/filepath"
	"testing"

	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

// TestIssueReproduction reproduces the panic from the user-provided repro.
func TestIssueReproduction(t *testing.T) {
	cfg := &load.Config{
		Dir: filepath.Join("..", "repro", "repro"),
	}

	insts := load.Instances([]string{"./sub"}, cfg)
	if len(insts) == 0 {
		t.Fatal("expected instances to be loaded, but found none")
	}
	if insts[0].Err != nil {
		t.Fatalf("expected no error loading instances, but got %v", insts[0].Err)
	}

	ctx := cuecontext.New()
	val := ctx.BuildInstance(insts[0])
	if err := val.Err(); err != nil {
		t.Fatalf("BuildInstance failed: %v", err)
	}
}
