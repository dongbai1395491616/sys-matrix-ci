// Package report formats kmod-verify inspection results into modinfo text, JSON, Markdown, and SHA256SUMS.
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

	"github.com/dongbai1395491616/kmod-matrix-ci/internal/elfcheck"
)

// RenderModinfoText produces human-readable modinfo/readelf metadata text.
func RenderModinfoText(r *elfcheck.ModuleReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "filename:       %s\n", r.File)
	fmt.Fprintf(&b, "arch:           %s (%s / %s)\n", r.Arch, r.ELFClass, r.ELFType)
	fmt.Fprintf(&b, "vermagic:       %s\n", r.Vermagic)
	fmt.Fprintf(&b, "license:        %s\n", r.License)
	if r.Version != "" {
		fmt.Fprintf(&b, "version:        %s\n", r.Version)
	}
	if r.Author != "" {
		fmt.Fprintf(&b, "author:         %s\n", r.Author)
	}
	if r.Description != "" {
		fmt.Fprintf(&b, "description:    %s\n", r.Description)
	}
	if r.RHELVersion != "" {
		fmt.Fprintf(&b, "rhelversion:    %s\n", r.RHELVersion)
	}
	fmt.Fprintf(&b, "depends:        %s\n", r.Depends)
	fmt.Fprintf(&b, "modversions:    %t\n", r.HasModVersions)
	fmt.Fprintf(&b, "undef_symbols:  %d\n", len(r.UndefinedSymbols))
	fmt.Fprintf(&b, "sha256:         %s\n", r.SHA256)
	fmt.Fprintf(&b, "status:         %s\n", passFailWord(r.Passed))
	for _, v := range r.Violations {
		fmt.Fprintf(&b, "violation:      [%s] %s\n", v.Code, v.Message)
	}
	return b.String()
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

// RenderMatrixMarkdown aggregates multiple target ModuleReports into a GitHub Job Summary table.
func RenderMatrixMarkdown(reports []*elfcheck.ModuleReport) string {
	sorted := make([]*elfcheck.ModuleReport, len(reports))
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
		"## 🧩 kmod-matrix-ci · Kernel Module Build & ELF Verification Matrix",
		"",
		fmt.Sprintf("- **Targets Verified**: `%d / %d` passed", passed, len(sorted)),
		"",
		"| Target | Module | ELF Arch | Vermagic | License | Symbols | Status | SHA256 (short) |",
		"| :--- | :--- | :---: | :--- | :--- | :---: | :---: | :--- |",
	}
	for _, r := range sorted {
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
		vermagic := strings.ReplaceAll(strings.TrimSpace(r.Vermagic), "|", `\|`)
		out = append(out, fmt.Sprintf(
			"| `%s` | `%s` | `%s` | `%s` | `%s` | `%d` | %s | `%s` |",
			target, r.File, r.Arch, vermagic, r.License, len(r.UndefinedSymbols), status, shortHash,
		))
	}
	return strings.Join(out, "\n") + "\n"
}

// CollectVerifyReports loads all verify.json files inside a matrix output directory.
func CollectVerifyReports(dir string) ([]*elfcheck.ModuleReport, error) {
	var reports []*elfcheck.ModuleReport
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || d.Name() != "verify.json" {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var rep elfcheck.ModuleReport
		if err := json.Unmarshal(raw, &rep); err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		reports = append(reports, &rep)
		return nil
	})
	return reports, err
}

// ComputeSHA256Sums hashes all .tar.gz, .zip, and .ko artifacts inside dir.
func ComputeSHA256Sums(dir string) (string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		name := d.Name()
		if strings.HasSuffix(name, ".tar.gz") || strings.HasSuffix(name, ".zip") || strings.HasSuffix(name, ".ko") {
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

func passFailWord(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}
