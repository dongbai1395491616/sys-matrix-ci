package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dongbai1395491616/sys-matrix-ci/internal/elfcheck"
)

func TestRunVersionAndHelp(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"version"}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(out.String(), "sys-verify") {
		t.Fatalf("unexpected version output: %q", out.String())
	}

	out.Reset()
	if code := Run([]string{"help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "inspect") {
		t.Fatalf("unexpected help result: code=%d out=%q", code, out.String())
	}
}

func TestRunSummaryMixedArtifacts(t *testing.T) {
	tmp := t.TempDir()
	kmodDir := filepath.Join(tmp, "centos7-x86_64")
	osDir := filepath.Join(tmp, "baremetal-arm64")
	if err := os.MkdirAll(kmodDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(osDir, 0o755); err != nil {
		t.Fatal(err)
	}

	kmodRep := elfcheck.ArtifactReport{
		Kind:     elfcheck.KindKmod,
		Target:   "centos7-x86_64",
		File:     "hello_kmod.ko",
		Arch:     "x86_64",
		Vermagic: "3.10.0-1160.el7.x86_64 SMP",
		License:  "GPL",
		SHA256:   "abcdef1234567890abcdef1234567890",
		Passed:   true,
	}
	osRep := elfcheck.ArtifactReport{
		Kind:         elfcheck.KindKernelELF,
		Target:       "baremetal-arm64",
		File:         "mini_microkernel.elf",
		Arch:         "arm64",
		EntryPoint:   "0x40080000",
		LoadSegments: 1,
		LoadMemBytes: 65536,
		QEMUBoot:     "pass",
		SHA256:       "1234567890abcdef1234567890abcdef",
		Passed:       true,
	}

	b1, _ := json.Marshal(kmodRep)
	b2, _ := json.Marshal(osRep)
	_ = os.WriteFile(filepath.Join(kmodDir, "verify.json"), b1, 0o644)
	_ = os.WriteFile(filepath.Join(osDir, "verify.json"), b2, 0o644)
	_ = os.WriteFile(filepath.Join(kmodDir, "hello_kmod.ko"), []byte("dummy-ko"), 0o644)
	_ = os.WriteFile(filepath.Join(osDir, "mini_microkernel.elf"), []byte("dummy-elf"), 0o644)

	mdPath := filepath.Join(tmp, "MATRIX_SUMMARY.md")
	shaPath := filepath.Join(tmp, "SHA256SUMS.txt")
	var out, errBuf bytes.Buffer
	code := Run([]string{"summary", "--in", tmp, "--markdown-out", mdPath, "--sha256-out", shaPath}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stderr=%s", code, errBuf.String())
	}
	md := out.String()
	for _, want := range []string{"sys-matrix-ci", "2 / 2", "centos7-x86_64", "baremetal-arm64", "0x40080000", "QEMU ✅"} {
		if !strings.Contains(md, want) {
			t.Fatalf("expected %q in summary markdown:\n%s", want, md)
		}
	}
	shaBytes, err := os.ReadFile(shaPath)
	if err != nil || !strings.Contains(string(shaBytes), "mini_microkernel.elf") || !strings.Contains(string(shaBytes), "hello_kmod.ko") {
		t.Fatalf("unexpected SHA256SUMS: %q (err=%v)", string(shaBytes), err)
	}
}

func TestRunInspectErrorsAndRealBinary(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"unknown-cmd"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 for unknown subcommand, got %d", code)
	}
	if code := Run([]string{"inspect"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 for missing path, got %d", code)
	}
	if code := Run([]string{"inspect", filepath.Join(t.TempDir(), "missing.elf")}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 for missing binary, got %d", code)
	}
}
