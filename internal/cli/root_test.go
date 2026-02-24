package cli

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"svg2png/internal/convert"
)

type fakeConverter struct {
	result convert.Result
	err    error

	gotIn  string
	gotOut string
	gotOpt convert.Options
}

func (f *fakeConverter) Convert(inputPath, outputPath string, opt convert.Options) (convert.Result, error) {
	f.gotIn = inputPath
	f.gotOut = outputPath
	f.gotOpt = opt
	return f.result, f.err
}

func TestRootCmdRequiresFlags(t *testing.T) {
	t.Parallel()

	cmd := NewRootCmdWithFactory(func() converter { return &fakeConverter{} })
	cmd.SetArgs(nil)
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error when required flags are missing")
	}
}

func TestRootCmdSuccess(t *testing.T) {
	t.Parallel()

	fake := &fakeConverter{
		result: convert.Result{Total: 1, Success: 1},
	}
	cmd := NewRootCmdWithFactory(func() converter { return fake })
	cmd.SetArgs([]string{"-i", "a.svg", "-o", "a.png", "-r", "-w", "3"})

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if fake.gotIn != "a.svg" || fake.gotOut != "a.png" {
		t.Fatalf("unexpected args: in=%s out=%s", fake.gotIn, fake.gotOut)
	}
	if !fake.gotOpt.Recursive || fake.gotOpt.Workers != 3 {
		t.Fatalf("unexpected options: %+v", fake.gotOpt)
	}
	if fake.gotOpt.Progress == nil {
		t.Fatalf("expected progress reporter to be set")
	}
	out := outBuf.String()
	if !strings.Contains(out, "completed: processed=1 success=1 failed=0") {
		t.Fatalf("unexpected stdout: %s", out)
	}
	if errBuf.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", errBuf.String())
	}
}

func TestRootCmdPartialFailure(t *testing.T) {
	t.Parallel()

	fake := &fakeConverter{
		result: convert.Result{
			Total:   2,
			Success: 1,
			Failed:  1,
			Failures: []convert.Failure{
				{Input: "a.svg", Output: "a.png", Err: errors.New("boom")},
			},
		},
		err: fmt.Errorf("x: %w", convert.ErrPartialFailure),
	}
	cmd := NewRootCmdWithFactory(func() converter { return fake })
	cmd.SetArgs([]string{"--in", "in", "--out", "out"})

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(outBuf.String(), "completed: processed=2 success=1 failed=1") {
		t.Fatalf("unexpected stdout: %s", outBuf.String())
	}
	if !strings.Contains(errBuf.String(), "failed: a.svg -> a.png: boom") {
		t.Fatalf("unexpected stderr: %s", errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "partial failure:") {
		t.Fatalf("unexpected stderr: %s", errBuf.String())
	}
}

func TestRootCmdGenericError(t *testing.T) {
	t.Parallel()

	fake := &fakeConverter{
		result: convert.Result{},
		err:    errors.New("any error"),
	}
	cmd := NewRootCmdWithFactory(func() converter { return fake })
	cmd.SetArgs([]string{"--in", "in.svg", "--out", "out.png"})

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(errBuf.String(), "error: any error") {
		t.Fatalf("unexpected stderr: %s", errBuf.String())
	}
}

func TestParseWorkers(t *testing.T) {
	t.Parallel()

	auto, err := parseWorkers("auto")
	if err != nil {
		t.Fatalf("parseWorkers(auto) error = %v", err)
	}
	if auto < 1 || auto > convert.MaxWorkers {
		t.Fatalf("unexpected auto workers: %d", auto)
	}
	expectedAuto := runtime.NumCPU()
	if expectedAuto > convert.MaxWorkers {
		expectedAuto = convert.MaxWorkers
	}
	if expectedAuto < 1 {
		expectedAuto = 1
	}
	if auto != expectedAuto {
		t.Fatalf("auto workers mismatch: got %d want %d", auto, expectedAuto)
	}

	got, err := parseWorkers("4")
	if err != nil || got != 4 {
		t.Fatalf("parseWorkers(4) = %d, %v", got, err)
	}

	_, err = parseWorkers("0")
	if err == nil {
		t.Fatal("expected error for workers=0")
	}

	_, err = parseWorkers("33")
	if err == nil {
		t.Fatal("expected error for workers=33")
	}

	_, err = parseWorkers("abc")
	if err == nil {
		t.Fatal("expected error for workers=abc")
	}
}

func TestProgressReporterOutput(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	reporter := newThrottledProgressReporter(&out, 0)

	reporter.OnStart(convert.ProgressSnapshot{
		Mode:      "directory",
		Recursive: true,
		Workers:   4,
		Total:     8,
	})
	reporter.OnUpdate(convert.ProgressSnapshot{
		Total:   8,
		Done:    4,
		Success: 3,
		Failed:  1,
	})

	text := out.String()
	if !strings.Contains(text, "starting: mode=directory recursive=true workers=4 total=8") {
		t.Fatalf("unexpected reporter output: %s", text)
	}
	if !strings.Contains(text, "progress: 4/8 (50.0%) success=3 failed=1") {
		t.Fatalf("unexpected reporter output: %s", text)
	}
}

func TestProgressReporterThrottle(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	reporter := newThrottledProgressReporter(&out, time.Hour)

	reporter.OnUpdate(convert.ProgressSnapshot{
		Total:   10,
		Done:    1,
		Success: 1,
		Failed:  0,
	})
	reporter.OnUpdate(convert.ProgressSnapshot{
		Total:   10,
		Done:    1,
		Success: 1,
		Failed:  0,
	})
	reporter.OnUpdate(convert.ProgressSnapshot{
		Total:   10,
		Done:    10,
		Success: 9,
		Failed:  1,
	})

	text := out.String()
	if strings.Count(text, "progress:") != 2 {
		t.Fatalf("unexpected progress count: %s", text)
	}
}

func TestNewRootCmd(t *testing.T) {
	t.Parallel()

	cmd := NewRootCmd()
	if cmd == nil {
		t.Fatal("expected command")
	}
	if cmd.Use != "svg2png" {
		t.Fatalf("unexpected use: %s", cmd.Use)
	}
}
