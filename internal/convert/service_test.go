package convert

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type mockRunner struct {
	mu    sync.Mutex
	calls []runCall
	fail  map[string]error
}

type runCall struct {
	name string
	args []string
}

func (m *mockRunner) Run(name string, args ...string) error {
	m.mu.Lock()
	m.calls = append(m.calls, runCall{name: name, args: append([]string(nil), args...)})
	m.mu.Unlock()
	if len(args) < 3 {
		return errors.New("invalid args")
	}
	input := args[2]
	if err, ok := m.fail[input]; ok {
		return err
	}
	return nil
}

func (m *mockRunner) Calls() []runCall {
	m.mu.Lock()
	defer m.mu.Unlock()

	copied := make([]runCall, len(m.calls))
	copy(copied, m.calls)
	return copied
}

func TestConvertFileSuccess(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	in := filepath.Join(tmp, "icon.svg")
	out := filepath.Join(tmp, "out", "icon.png")
	mustWriteSVG(t, in)

	r := &mockRunner{fail: map[string]error{}}
	svc := NewService(r)

	got, err := svc.Convert(in, out, Options{Workers: 4})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if got.Total != 1 || got.Success != 1 || got.Failed != 0 {
		t.Fatalf("unexpected result: %+v", got)
	}
	calls := r.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 command call, got %d", len(calls))
	}
	if calls[0].name != "rsvg-convert" {
		t.Fatalf("command = %s", calls[0].name)
	}
	wantArgs := []string{"-o", out, in}
	for i := range wantArgs {
		if calls[0].args[i] != wantArgs[i] {
			t.Fatalf("args[%d] = %s want %s", i, calls[0].args[i], wantArgs[i])
		}
	}
}

func TestConvertDirectoryPartialFailure(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	inRoot := filepath.Join(tmp, "in")
	outRoot := filepath.Join(tmp, "out")

	a := filepath.Join(inRoot, "a.svg")
	b := filepath.Join(inRoot, "nested", "b.svg")
	mustWriteSVG(t, a)
	mustWriteSVG(t, b)
	mustWriteText(t, filepath.Join(inRoot, "ignore.txt"), "x")

	r := &mockRunner{
		fail: map[string]error{
			b: errors.New("boom"),
		},
	}
	svc := NewService(r)

	got, err := svc.Convert(inRoot, outRoot, Options{Recursive: true, Workers: 2})
	if err == nil {
		t.Fatal("expected partial failure")
	}
	if !errors.Is(err, ErrPartialFailure) {
		t.Fatalf("expected ErrPartialFailure, got %v", err)
	}
	if got.Total != 2 || got.Success != 1 || got.Failed != 1 {
		t.Fatalf("unexpected result: %+v", got)
	}
	if len(got.Failures) != 1 {
		t.Fatalf("expected 1 failure, got %d", len(got.Failures))
	}
	if !strings.Contains(got.Failures[0].Input, "b.svg") {
		t.Fatalf("unexpected failure input: %+v", got.Failures[0])
	}
}

func TestConvertNonSVGInputFile(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	in := filepath.Join(tmp, "a.txt")
	out := filepath.Join(tmp, "out.png")
	mustWriteText(t, in, "x")

	svc := NewService(&mockRunner{fail: map[string]error{}})
	_, err := svc.Convert(in, out, Options{})
	if err == nil {
		t.Fatal("expected error for non-svg input")
	}
	if !strings.Contains(err.Error(), "not .svg") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConvertDirectoryWithoutSVG(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	inRoot := filepath.Join(tmp, "in")
	outRoot := filepath.Join(tmp, "out")
	if err := os.MkdirAll(inRoot, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	mustWriteText(t, filepath.Join(inRoot, "a.txt"), "x")

	svc := NewService(&mockRunner{fail: map[string]error{}})
	_, err := svc.Convert(inRoot, outRoot, Options{Recursive: false})
	if err == nil {
		t.Fatal("expected error when no svg files exist")
	}
	if !strings.Contains(err.Error(), "use --recursive/-r") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConvertInputValidation(t *testing.T) {
	t.Parallel()

	svc := NewService(&mockRunner{fail: map[string]error{}})
	_, err := svc.Convert("", "", Options{})
	if err == nil {
		t.Fatal("expected input validation error")
	}
	if !strings.Contains(err.Error(), "both -in and -out are required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConvertFileRunnerNotFound(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	in := filepath.Join(tmp, "a.svg")
	out := filepath.Join(tmp, "a.png")
	mustWriteSVG(t, in)

	svc := NewService(&mockRunner{
		fail: map[string]error{
			in: exec.ErrNotFound,
		},
	})
	_, err := svc.Convert(in, out, Options{})
	if err == nil {
		t.Fatal("expected error for missing rsvg-convert")
	}
	if !strings.Contains(err.Error(), "not installed or not in PATH") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConvertDirectoryNonRecursiveOnlyRootFiles(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	inRoot := filepath.Join(tmp, "in")
	outRoot := filepath.Join(tmp, "out")

	rootFile := filepath.Join(inRoot, "root.svg")
	nestedFile := filepath.Join(inRoot, "nested", "child.svg")
	mustWriteSVG(t, rootFile)
	mustWriteSVG(t, nestedFile)

	r := &mockRunner{fail: map[string]error{}}
	svc := NewService(r)

	got, err := svc.Convert(inRoot, outRoot, Options{Recursive: false, Workers: 8})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if got.Total != 1 || got.Success != 1 || got.Failed != 0 {
		t.Fatalf("unexpected result: %+v", got)
	}
	calls := r.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 command call, got %d", len(calls))
	}
	if !strings.HasSuffix(calls[0].args[2], "root.svg") {
		t.Fatalf("unexpected input call: %v", calls[0].args)
	}
}

func mustWriteSVG(t *testing.T, path string) {
	t.Helper()
	mustWriteText(t, path, `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"></svg>`)
}

func mustWriteText(t *testing.T, path string, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
