package convert

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestConvertWithRealCommand(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert not found in PATH")
	}

	tmp := t.TempDir()
	in := filepath.Join(tmp, "sample.svg")
	out := filepath.Join(tmp, "sample.png")

	body := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><rect x="0" y="0" width="4" height="4" fill="red"/></svg>`
	if err := os.WriteFile(in, []byte(body), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	svc := NewService(CommandRunner{})
	result, err := svc.Convert(in, out, Options{})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if result.Total != 1 || result.Success != 1 || result.Failed != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}

	info, err := os.Stat(out)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("output png is empty")
	}
}
