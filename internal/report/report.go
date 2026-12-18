// Package report formats sys-verify inspection results into text, JSON, Markdown, and SHA256SUMS.
package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dongbai1395491616/sys-matrix-ci/internal/elfcheck"
)

// RenderInspectText produces human-readable modinfo/readelf metadata text.
func RenderInspectText(r *elfcheck.ArtifactReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "filename:       %s\n", r.File)
	fmt.Fprintf(&b, "kind:           %s\n", r.Kind)
	fmt.Fprintf(&b, "arch:           %s (%s / %s)\n", r.Arch, r.ELFClass, r.ELFType)
	if r.Kind == elfcheck.KindKernelELF {
		writeKernelELFText(&b, r)
	} else {
		writeKmodText(&b, r)
	}
	fmt.Fprintf(&b, "sha256:         %s\n", r.SHA256)
	fmt.Fprintf(&b, "status:         %s\n", passFailWord(r.Passed))
	for _, v := range r.Violations {
		fmt.Fprintf(&b, "violation:      [%s] %s\n", v.Code, v.Message)
	}
	return b.String()
}

func writeKmodText(b *strings.Builder, r *elfcheck.ArtifactReport) {
	fmt.Fprintf(b, "vermagic:       %s\n", r.Vermagic)
	fmt.Fprintf(b, "license:        %s\n", r.License)
	if r.Version != "" {
		fmt.Fprintf(b, "version:        %s\n", r.Version)
	}
	if r.Author != "" {
		fmt.Fprintf(b, "author:         %s\n", r.Author)
	}
	if r.Description != "" {
		fmt.Fprintf(b, "description:    %s\n", r.Description)
	}
	if r.RHELVersion != "" {
		fmt.Fprintf(b, "rhelversion:    %s\n", r.RHELVersion)
	}
	fmt.Fprintf(b, "depends:        %s\n", r.Depends)
	fmt.Fprintf(b, "modversions:    %t\n", r.HasModVersions)
	fmt.Fprintf(b, "undef_symbols:  %d\n", len(r.UndefinedSymbols))
}

func writeKernelELFText(b *strings.Builder, r *elfcheck.ArtifactReport) {
	fmt.Fprintf(b, "entry_point:    %s\n", r.EntryPoint)
	fmt.Fprintf(b, "pt_load:        %d (%d bytes)\n", r.LoadSegments, r.LoadMemBytes)
	fmt.Fprintf(b, "static_kernel:  %t\n", !r.HasInterp)
	fmt.Fprintf(b, "has_text:       %t\n", r.HasTextSection)
	if r.QEMUBoot != "" {
		fmt.Fprintf(b, "qemu_boot:      %s\n", r.QEMUBoot)
	}
	if len(r.Sections) > 0 {
		fmt.Fprintf(b, "sections:       %s\n", strings.Join(r.Sections, ", "))
	}
}

// RenderJSON encodes any report struct as indented UTF-8 JSON.
func RenderJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderMatrixMarkdown aggregates multiple ArtifactReports into a GitHub Job Summary table.
func RenderMatrixMarkdown(reports []*elfcheck.ArtifactReport) string {
	sorted := make([]*elfcheck.ArtifactReport, len(reports))
	copy(sorted, reports)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Target != sorted[j].Target {
			return sorted[i].Target < sorted[j].Target
		}
		return sorted[i].File < sorted[j].File
	})

	passed := 0
	for _, r := range sorted {
		if r.Passed {
			passed++
		}
	}

	out := []string{
		"## 🧩 sys-matrix-ci · Cross-Platform Kernel & OS ELF Verification Matrix",
		"",
		fmt.Sprintf("- **Targets Verified**: `%d / %d` passed", passed, len(sorted)),
		"",
		"| Target | Kind | Artifact | ELF Arch | Details (Vermagic / Entry & Segments) | Policy / Boot | Status | SHA256 (short) |",
		"| :--- | :---: | :--- | :---: | :--- | :--- | :---: | :--- |",
	}
	for _, r := range sorted {
		out = append(out, formatMatrixRow(r))
	}
	return strings.Join(out, "\n") + "\n"
}

func formatMatrixRow(r *elfcheck.ArtifactReport) string {
	status := "✅ PASS"
	if !r.Passed {
		status = "❌ FAIL"
	}
	shortHash := r.SHA256
	if len(shortHash) > 12 {
		shortHash = shortHash[:12]
	}
	target := r.Target
	if target == "" {
		target = "-"
	}
	kind := r.Kind
	if kind == "" {
		kind = elfcheck.KindKmod
	}

	var details, policy string
	if kind == elfcheck.KindKernelELF {
		details = fmt.Sprintf("entry %s · %d PT_LOAD (%s)", r.EntryPoint, r.LoadSegments, formatBytes(r.LoadMemBytes))
		policy = formatBootBadge(r.QEMUBoot)
	} else {
		details = strings.ReplaceAll(strings.TrimSpace(r.Vermagic), "|", `\|`)
		policy = fmt.Sprintf("`%s` (%d syms)", r.License, len(r.UndefinedSymbols))
	}
	return fmt.Sprintf(
		"| `%s` | `%s` | `%s` | `%s` | `%s` | %s | %s | `%s` |",
		target, kind, r.File, r.Arch, details, policy, status, shortHash,
	)
}

func formatBootBadge(qemuBoot string) string {
	switch qemuBoot {
	case "pass":
		return "static · QEMU ✅"
	case "fail":
		return "static · QEMU ❌"
	case "skipped":
		return "static · QEMU skip"
	default:
		return "static ELF"
	}
}

func formatBytes(n uint64) string {
	if n >= 1024*1024 {
		return fmt.Sprintf("%.1f MiB", float64(n)/(1024*1024))
	}
	if n >= 1024 {
		return fmt.Sprintf("%d KiB", n/1024)
	}
	return fmt.Sprintf("%d B", n)
}

// CollectVerifyReports loads all verify.json files inside a matrix output directory.
func CollectVerifyReports(dir string) ([]*elfcheck.ArtifactReport, error) {
	var reports []*elfcheck.ArtifactReport
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || (d.Name() != "verify.json" && !strings.HasSuffix(d.Name(), ".verify.json")) {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var rep elfcheck.ArtifactReport
		if err := json.Unmarshal(raw, &rep); err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		reports = append(reports, &rep)
		return nil
	})
	return reports, err
}

// ComputeSHA256Sums hashes all release archives and binary artifacts inside dir.
func ComputeSHA256Sums(dir string) (string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		if isHashableArtifact(d.Name()) {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)

	var b strings.Builder
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		sum := sha256.Sum256(raw)
		rel, err := filepath.Rel(dir, f)
		if err != nil {
			rel = filepath.Base(f)
		}
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(sum[:]), filepath.ToSlash(rel))
	}
	return b.String(), nil
}

func isHashableArtifact(name string) bool {
	for _, ext := range []string{".tar.gz", ".zip", ".ko", ".elf", ".bin"} {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return false
}

func passFailWord(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}
