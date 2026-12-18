package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dongbai1395491616/sys-matrix-ci/internal/elfcheck"
)

func TestRenderInspectTextAndMatrixMarkdown(t *testing.T) {
	kmod := &elfcheck.ArtifactReport{
		Kind:             elfcheck.KindKmod,
		Target:           "centos7-x86_64",
		File:             "hello_kmod.ko",
		ELFClass:         "ELFCLASS64",
		ELFType:          "ET_REL",
		Arch:             "x86_64",
		Vermagic:         "3.10.0-1160.el7.x86_64 SMP | custom",
		License:          "GPL",
		Version:          "0.1.0",
		Author:           "dong bai",
		Description:      "sample driver",
		RHELVersion:      "7.9",
		HasModVersions:   true,
		UndefinedSymbols: []string{"printk"},
		SHA256:           "0123456789abcdef0123456789abcdef",
		Passed:           true,
	}
	elfImg := &elfcheck.ArtifactReport{
		Kind:           elfcheck.KindKernelELF,
		Target:         "baremetal-arm64",
		File:           "mini_microkernel.elf",
		ELFClass:       "ELFCLASS64",
		ELFType:        "ET_EXEC",
		Arch:           "arm64",
		EntryPoint:     "0x40080000",
		LoadSegments:   2,
		LoadMemBytes:   2 * 1024 * 1024,
		HasTextSection: true,
		Sections:       []string{".bss", ".text"},
		QEMUBoot:       "fail",
		SHA256:         "fedcba9876543210fedcba9876543210",
		Passed:         false,
		Violations:     []elfcheck.CheckViolation{{Code: "ELF008", Message: "QEMU boot failed"}},
	}

	ktxt := RenderInspectText(kmod)
	for _, want := range []string{"rhelversion:    7.9", "modversions:    true", "status:         PASS"} {
		if !strings.Contains(ktxt, want) {
			t.Fatalf("missing %q in kmod text:\n%s", want, ktxt)
		}
	}
	etxt := RenderInspectText(elfImg)
	for _, want := range []string{"entry_point:    0x40080000", "qemu_boot:      fail", "[ELF008]"} {
		if !strings.Contains(etxt, want) {
			t.Fatalf("missing %q in kernel-elf text:\n%s", want, etxt)
		}
	}

	md := RenderMatrixMarkdown([]*elfcheck.ArtifactReport{kmod, elfImg})
	for _, want := range []string{"1 / 2", `\| custom`, "2.0 MiB", "QEMU ❌", "❌ FAIL", "✅ PASS"} {
		if !strings.Contains(md, want) {
			t.Fatalf("missing %q in matrix markdown:\n%s", want, md)
		}
	}
}

func TestCollectMultiModuleReportsAndSHA256Sums(t *testing.T) {
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "centos7-x86_64")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	r1 := elfcheck.ArtifactReport{Kind: elfcheck.KindKmod, Target: "centos7-x86_64", File: "a.ko", Passed: true}
	r2 := elfcheck.ArtifactReport{Kind: elfcheck.KindKmod, Target: "centos7-x86_64", File: "b.ko", Passed: true}
	b1, _ := json.Marshal(r1)
	b2, _ := json.Marshal(r2)
	_ = os.WriteFile(filepath.Join(dir, "a.verify.json"), b1, 0o644)
	_ = os.WriteFile(filepath.Join(dir, "b.verify.json"), b2, 0o644)
	_ = os.WriteFile(filepath.Join(dir, "a.ko"), []byte("ko-a"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "kernel.bin"), []byte("bin-k"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("skip"), 0o644)

	reps, err := CollectVerifyReports(tmp)
	if err != nil || len(reps) != 2 {
		t.Fatalf("expected 2 multi-module verify reports, got %d (err=%v)", len(reps), err)
	}

	sums, err := ComputeSHA256Sums(tmp)
	if err != nil {
		t.Fatalf("ComputeSHA256Sums failed: %v", err)
	}
	if !strings.Contains(sums, "a.ko") || !strings.Contains(sums, "kernel.bin") || strings.Contains(sums, "notes.txt") {
		t.Fatalf("unexpected SHA256SUMS:\n%s", sums)
	}
}
