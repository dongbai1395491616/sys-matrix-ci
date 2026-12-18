// Package elfcheck natively inspects Linux kernel modules (.ko) using Go stdlib debug/elf.
package elfcheck

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ExpectOptions configures deterministic policy gates for a compiled kernel module.
type ExpectOptions struct {
	TargetName           string
	ExpectedArch         string
	ExpectedVermagicPref string
	RequireGPL           bool
}

// CheckViolation records one failed binary verification check.
type CheckViolation struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ModuleReport captures full ELF, .modinfo, symbol, and hash telemetry for one .ko file.
type ModuleReport struct {
	Target           string            `json:"target,omitempty"`
	File             string            `json:"file"`
	SizeBytes        int64             `json:"size_bytes"`
	SHA256           string            `json:"sha256"`
	ELFClass         string            `json:"elf_class"`
	ELFType          string            `json:"elf_type"`
	Arch             string            `json:"arch"`
	Vermagic         string            `json:"vermagic"`
	License          string            `json:"license"`
	Author           string            `json:"author,omitempty"`
	Description      string            `json:"description,omitempty"`
	Version          string            `json:"version,omitempty"`
	SrcVersion       string            `json:"srcversion,omitempty"`
	Depends          string            `json:"depends,omitempty"`
	RHELVersion      string            `json:"rhelversion,omitempty"`
	Aliases          []string          `json:"aliases,omitempty"`
	Modinfo          map[string]string `json:"modinfo"`
	HasThisModule    bool              `json:"has_this_module"`
	HasModVersions   bool              `json:"has_modversions"`
	UndefinedSymbols []string          `json:"undefined_symbols"`
	Passed           bool              `json:"passed"`
	Violations       []CheckViolation  `json:"violations"`
}

// Inspect parses a .ko binary via debug/elf and evaluates all deterministic policy gates.
func Inspect(koPath string, opts ExpectOptions) (*ModuleReport, error) {
	raw, err := os.ReadFile(koPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", koPath, err)
	}
	sum := sha256.Sum256(raw)

	ef, err := elf.NewFile(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("parse ELF %s: %w", koPath, err)
	}
	defer ef.Close()

	modinfo, aliases := parseModinfoSection(ef)
	undefSyms := collectUndefinedSymbols(ef)

	rep := &ModuleReport{
		Target:           opts.TargetName,
		File:             filepath.Base(koPath),
		SizeBytes:        int64(len(raw)),
		SHA256:           hex.EncodeToString(sum[:]),
		ELFClass:         ef.Class.String(),
		ELFType:          ef.Type.String(),
		Arch:             normalizeArch(ef.Machine),
		Vermagic:         modinfo["vermagic"],
		License:          modinfo["license"],
		Author:           modinfo["author"],
		Description:      modinfo["description"],
		Version:          modinfo["version"],
		SrcVersion:       modinfo["srcversion"],
		Depends:          modinfo["depends"],
		RHELVersion:      modinfo["rhelversion"],
		Aliases:          aliases,
		Modinfo:          modinfo,
		HasThisModule:    ef.Section(".gnu.linkonce.this_module") != nil,
		HasModVersions:   ef.Section("__versions") != nil,
		UndefinedSymbols: undefSyms,
		Violations:       make([]CheckViolation, 0),
	}

	evaluateGates(rep, ef.Type, opts)
	rep.Passed = len(rep.Violations) == 0
	return rep, nil
}

func parseModinfoSection(ef *elf.File) (map[string]string, []string) {
	kv := make(map[string]string)
	var aliases []string
	sec := ef.Section(".modinfo")
	if sec == nil {
		return kv, aliases
	}
	data, err := sec.Data()
	if err != nil {
		return kv, aliases
	}
	for _, entry := range bytes.Split(data, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		k, v, ok := strings.Cut(string(entry), "=")
		if !ok {
			continue
		}
		if k == "alias" {
			aliases = append(aliases, v)
		} else if _, exists := kv[k]; !exists {
			kv[k] = v
		}
	}
	sort.Strings(aliases)
	return kv, aliases
}

func collectUndefinedSymbols(ef *elf.File) []string {
	syms, err := ef.Symbols()
	if err != nil {
		return make([]string, 0)
	}
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, s := range syms {
		if s.Section == elf.SHN_UNDEF && s.Name != "" && !seen[s.Name] {
			seen[s.Name] = true
			out = append(out, s.Name)
		}
	}
	sort.Strings(out)
	return out
}

func normalizeArch(m elf.Machine) string {
	switch m {
	case elf.EM_X86_64:
		return "x86_64"
	case elf.EM_AARCH64:
		return "arm64"
	case elf.EM_ARM:
		return "arm"
	case elf.EM_RISCV:
		return "riscv64"
	default:
		return m.String()
	}
}

func evaluateGates(rep *ModuleReport, elfType elf.Type, opts ExpectOptions) {
	if elfType != elf.ET_REL {
		rep.Violations = append(rep.Violations, CheckViolation{
			Code:    "KMOD001",
			Message: fmt.Sprintf("Expected relocatable ELF (ET_REL), got %s.", elfType),
		})
	}
	if !rep.HasThisModule {
		rep.Violations = append(rep.Violations, CheckViolation{
			Code:    "KMOD002",
			Message: "Missing .gnu.linkonce.this_module section (not a linked kernel module).",
		})
	}
	if rep.Vermagic == "" {
		rep.Violations = append(rep.Violations, CheckViolation{
			Code:    "KMOD003",
			Message: "Missing vermagic entry in .modinfo section.",
		})
	}
	if opts.ExpectedArch != "" && !archMatches(rep.Arch, opts.ExpectedArch) {
		rep.Violations = append(rep.Violations, CheckViolation{
			Code:    "KMOD004",
			Message: fmt.Sprintf("Architecture mismatch: binary is %s, expected %s.", rep.Arch, opts.ExpectedArch),
		})
	}
	if opts.ExpectedVermagicPref != "" && !strings.HasPrefix(rep.Vermagic, opts.ExpectedVermagicPref) {
		rep.Violations = append(rep.Violations, CheckViolation{
			Code:    "KMOD005",
			Message: fmt.Sprintf("Vermagic %q does not start with expected prefix %q.", rep.Vermagic, opts.ExpectedVermagicPref),
		})
	}
	if opts.RequireGPL && !isGPLCompatible(rep.License) {
		rep.Violations = append(rep.Violations, CheckViolation{
			Code:    "KMOD006",
			Message: fmt.Sprintf("License %q is not GPL-compatible (taints kernel / blocks GPL-only symbols).", rep.License),
		})
	}
}

func archMatches(actual, expected string) bool {
	a := strings.ToLower(strings.TrimSpace(actual))
	e := strings.ToLower(strings.TrimSpace(expected))
	if e == "aarch64" {
		e = "arm64"
	}
	if e == "amd64" {
		e = "x86_64"
	}
	return a == e
}

func isGPLCompatible(license string) bool {
	up := strings.ToUpper(strings.TrimSpace(license))
	return strings.Contains(up, "GPL")
}
