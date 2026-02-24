package fs

import (
	"path/filepath"
	"testing"
)

func TestMapOutputPath(t *testing.T) {
	t.Parallel()

	inputRoot := "/tmp/in"
	inputFile := "/tmp/in/nested/icon.SVG"
	outputRoot := "/tmp/out"

	got, err := MapOutputPath(inputRoot, inputFile, outputRoot)
	if err != nil {
		t.Fatalf("MapOutputPath() error = %v", err)
	}

	want := filepath.Join(outputRoot, "nested", "icon.png")
	if got != want {
		t.Fatalf("MapOutputPath() = %s want %s", got, want)
	}
}

func TestMapOutputPathOutsideRoot(t *testing.T) {
	t.Parallel()

	_, err := MapOutputPath("/tmp/in", "/tmp/elsewhere/a.svg", "/tmp/out")
	if err == nil {
		t.Fatal("expected error for file outside root")
	}
}
