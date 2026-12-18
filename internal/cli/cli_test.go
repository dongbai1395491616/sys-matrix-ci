package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dongbai1395491616/kmod-matrix-ci/internal/elfcheck"
)

func TestSummaryCollectsMatrixReportsAndSHA256(t *testing.T) {
	dir := t.TempDir()
	for _, item := range []struct {
		target string
		arch   string
		vm     string
	}{
		{"centos7-x86_64", "x86_64", "3.10.0-1160.el7.x86_64 SMP"},
		{"jetson-thor-arm64", "arm64", "6.8.12-sbsa SMP aarch64"},
	} {
		sub := filepath.Join(dir, item.target)
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		rep := elfcheck.ModuleReport{
			Target: item.target, File: "hello_kmod.ko", Arch: item.arch,
			Vermagic: item.vm, License: "GPL", SHA256: "abcdef0123456789abcdef",
			Passed: true, UndefinedSymbols: []string{"_printk"},
		}
		raw, _ := json.Marshal(rep)
		if err := os.WriteFile(filepath.Join(sub, "verify.json"), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sub, "hello_kmod.ko"), []byte("dummy-ko"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mdOut := filepath.Join(dir, "SUMMARY.md")
	shaOut := filepath.Join(dir, "SHA256SUMS.txt")
	var out, errBuf bytes.Buffer
	code := Run([]string{"summary", "--in", dir, "--markdown-out", mdOut, "--sha256-out", shaOut}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("summary failed (code=%d): %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "centos7-x86_64") || !strings.Contains(out.String(), "jetson-thor-arm64") {
		t.Fatalf("missing targets in summary markdown:\n%s", out.String())
	}
	shaBytes, err := os.ReadFile(shaOut)
	if err != nil || !strings.Contains(string(shaBytes), "hello_kmod.ko") {
		t.Fatalf("unexpected SHA256SUMS: %v %s", err, string(shaBytes))
	}
}
