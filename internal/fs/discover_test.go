package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverSVGFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "a.svg"), "<svg/>")
	mustWriteFile(t, filepath.Join(root, "b.SVG"), "<svg/>")
	mustWriteFile(t, filepath.Join(root, "c.txt"), "x")
	mustWriteFile(t, filepath.Join(root, "nested", "d.svg"), "<svg/>")
	mustWriteFile(t, filepath.Join(root, "nested", "e.png"), "png")

	got, err := DiscoverSVGFiles(root, true)
	if err != nil {
		t.Fatalf("DiscoverSVGFiles() error = %v", err)
	}

	want := []string{
		filepath.Join(root, "a.svg"),
		filepath.Join(root, "b.SVG"),
		filepath.Join(root, "nested", "d.svg"),
	}

	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entry[%d] mismatch: got %s want %s", i, got[i], want[i])
		}
	}
}

func TestDiscoverSVGFilesNonRecursive(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "a.svg"), "<svg/>")
	mustWriteFile(t, filepath.Join(root, "nested", "d.svg"), "<svg/>")

	got, err := DiscoverSVGFiles(root, false)
	if err != nil {
		t.Fatalf("DiscoverSVGFiles() error = %v", err)
	}

	want := []string{
		filepath.Join(root, "a.svg"),
	}

	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entry[%d] mismatch: got %s want %s", i, got[i], want[i])
		}
	}
}

func TestIsSVGFile(t *testing.T) {
	t.Parallel()

	cases := []struct {
		path string
		want bool
	}{
		{path: "a.svg", want: true},
		{path: "a.SVG", want: true},
		{path: "a.svgz", want: false},
		{path: "a.png", want: false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			if got := IsSVGFile(tc.path); got != tc.want {
				t.Fatalf("IsSVGFile(%q) = %v want %v", tc.path, got, tc.want)
			}
		})
	}
}

func mustWriteFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
