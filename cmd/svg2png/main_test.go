package main

import (
	"bytes"
	"testing"
)

func TestRunReturnsNonZeroWhenRequiredFlagsMissing(t *testing.T) {
	t.Parallel()

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer

	code := run(nil, &outBuf, &errBuf)
	if code != 1 {
		t.Fatalf("run() code = %d want 1", code)
	}
	if outBuf.Len() != 0 {
		t.Fatalf("unexpected stdout: %s", outBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", errBuf.String())
	}
}
