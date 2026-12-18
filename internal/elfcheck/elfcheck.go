// Package elfcheck natively inspects Linux kernel modules (.ko) and bare-metal/microkernel OS ELF images using Go stdlib debug/elf.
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

const (
	// KindAuto detects kmod (ET_REL) vs kernel-elf (ET_EXEC/ET_DYN) from the ELF header.
	KindAuto = "auto"
	// KindKmod validates Linux loadable kernel modules (.ko).
	KindKmod = "kmod"
	// KindKernelELF validates freestanding bare-metal, microkernel, or custom OS ELF images.
	KindKernelELF = "kernel-elf"
)

// ExpectOptions configures deterministic policy gates for a compiled binary artifact.
type ExpectOptions struct {
	TargetName           string
	Kind                 string
	ExpectedArch         string
	ExpectedVermagicPref string
	RequireGPL           bool
	ExpectedEntryPref    string
	RequireStatic        bool
	QEMUStatus           string
}

// CheckViolation records one failed binary verification check.
type CheckViolation struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ArtifactReport captures ELF, .modinfo / segment, symbol, boot, and hash telemetry for one binary.
type ArtifactReport struct {
	Kind             string            `json:"kind"`
	Target           string            `json:"target,omitempty"`
	File             string            `json:"file"`
	SizeBytes        int64             `json:"size_bytes"`
	SHA256           string            `json:"sha256"`
	ELFClass         string            `json:"elf_class"`
	ELFType          string            `json:"elf_type"`
	Arch             string            `json:"arch"`
	Vermagic         string            `json:"vermagic,omitempty"`
	License          string            `json:"license,omitempty"`
	Author           string            `json:"author,omitempty"`
	Description      string            `json:"description,omitempty"`
	Version          string            `json:"version,omitempty"`
	SrcVersion       string            `json:"srcversion,omitempty"`
	Depends          string            `json:"depends,omitempty"`
	RHELVersion      string            `json:"rhelversion,omitempty"`
	Aliases          []string          `json:"aliases,omitempty"`
	Modinfo          map[string]string `json:"modinfo,omitempty"`
	HasThisModule    bool              `json:"has_this_module,omitempty"`
	HasModVersions   bool              `json:"has_modversions,omitempty"`
	UndefinedSymbols []string          `json:"undefined_symbols,omitempty"`
	EntryPoint       string            `json:"entry_point,omitempty"`
	LoadSegments     int               `json:"load_segments,omitempty"`
	LoadMemBytes     uint64            `json:"load_mem_bytes,omitempty"`
	HasTextSection   bool              `json:"has_text_section,omitempty"`
	HasInterp        bool              `json:"has_interp,omitempty"`
	Sections         []string          `json:"sections,omitempty"`
	QEMUBoot         string            `json:"qemu_boot,omitempty"`
	Passed           bool              `json:"passed"`
	Violations       []CheckViolation  `json:"violations"`
}

// Inspect parses a Linux .ko or bare-metal/microkernel ELF via debug/elf and evaluates policy gates.
func Inspect(binPath string, opts ExpectOptions) (*ArtifactReport, error) {
	raw, err := os.ReadFile(binPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", binPath, err)
	}
	sum := sha256.Sum256(raw)

	ef, err := elf.NewFile(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("parse ELF %s: %w", binPath, err)
	}
	defer ef.Close()

	kind := resolveKind(opts.Kind, ef.Type)
	rep := &ArtifactReport{
		Kind:       kind,
		Target:     opts.TargetName,
		File:       filepath.Base(binPath),
		SizeBytes:  int64(len(raw)),
		SHA256:     hex.EncodeToString(sum[:]),
		ELFClass:   ef.Class.String(),
		ELFType:    ef.Type.String(),
		Arch:       normalizeArch(ef.Machine),
		QEMUBoot:   strings.ToLower(strings.TrimSpace(opts.QEMUStatus)),
		Violations: make([]CheckViolation, 0),
	}

	if kind == KindKernelELF {
		populateKernelELF(rep, ef)
		evaluateKernelELFGates(rep, ef.Type, opts)
	} else {
		populateKmod(rep, ef)
		evaluateKmodGates(rep, ef.Type, opts)
	}

	rep.Passed = len(rep.Violations) == 0
	return rep, nil
}

func resolveKind(requested string, elfType elf.Type) string {
	switch strings.ToLower(strings.TrimSpace(requested)) {
	case KindKmod:
		return KindKmod
	case KindKernelELF, "elf", "os", "baremetal", "microkernel":
		return KindKernelELF
	default:
		if elfType == elf.ET_REL {
			return KindKmod
		}
		return KindKernelELF
	}
}

func populateKmod(rep *ArtifactReport, ef *elf.File) {
	modinfo, aliases := parseModinfoSection(ef)
	rep.Vermagic = modinfo["vermagic"]
	rep.License = modinfo["license"]
	rep.Author = modinfo["author"]
	rep.Description = modinfo["description"]
	rep.Version = modinfo["version"]
	rep.SrcVersion = modinfo["srcversion"]
	rep.Depends = modinfo["depends"]
	rep.RHELVersion = modinfo["rhelversion"]
	rep.Aliases = aliases
	rep.Modinfo = modinfo
	rep.HasThisModule = ef.Section(".gnu.linkonce.this_module") != nil
	rep.HasModVersions = ef.Section("__versions") != nil
	rep.UndefinedSymbols = collectUndefinedSymbols(ef)
}

func populateKernelELF(rep *ArtifactReport, ef *elf.File) {
	rep.EntryPoint = fmt.Sprintf("0x%x", ef.Entry)
	for _, p := range ef.Progs {
		switch p.Type {
		case elf.PT_LOAD:
			rep.LoadSegments++
			rep.LoadMemBytes += p.Memsz
		case elf.PT_INTERP:
			rep.HasInterp = true
		}
	}
	secs := make([]string, 0, len(ef.Sections))
	for _, s := range ef.Sections {
		if s.Name == "" {
			continue
		}
		if s.Name == ".text" || strings.HasPrefix(s.Name, ".text.") {
			rep.HasTextSection = true
		}
		secs = append(secs, s.Name)
	}
	sort.Strings(secs)
	rep.Sections = secs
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

func evaluateKmodGates(rep *ArtifactReport, elfType elf.Type, opts ExpectOptions) {
	if elfType != elf.ET_REL {
		addViolation(rep, "KMOD001", fmt.Sprintf("Expected relocatable ELF (ET_REL), got %s.", elfType))
	}
	if !rep.HasThisModule {
		addViolation(rep, "KMOD002", "Missing .gnu.linkonce.this_module section (not a linked kernel module).")
	}
	if rep.Vermagic == "" {
		addViolation(rep, "KMOD003", "Missing vermagic entry in .modinfo section.")
	}
	if opts.ExpectedArch != "" && !archMatches(rep.Arch, opts.ExpectedArch) {
		addViolation(rep, "KMOD004", fmt.Sprintf("Architecture mismatch: binary is %s, expected %s.", rep.Arch, opts.ExpectedArch))
	}
	if opts.ExpectedVermagicPref != "" && !strings.HasPrefix(rep.Vermagic, opts.ExpectedVermagicPref) {
		addViolation(rep, "KMOD005", fmt.Sprintf("Vermagic %q does not start with expected prefix %q.", rep.Vermagic, opts.ExpectedVermagicPref))
	}
	if opts.RequireGPL && !isGPLCompatible(rep.License) {
		addViolation(rep, "KMOD006", fmt.Sprintf("License %q is not GPL-compatible (taints kernel / blocks GPL-only symbols).", rep.License))
	}
}

func evaluateKernelELFGates(rep *ArtifactReport, elfType elf.Type, opts ExpectOptions) {
	if elfType != elf.ET_EXEC && elfType != elf.ET_DYN {
		addViolation(rep, "ELF001", fmt.Sprintf("Expected executable/PIE kernel ELF (ET_EXEC or ET_DYN), got %s.", elfType))
	}
	if rep.LoadSegments == 0 {
		addViolation(rep, "ELF002", "Kernel ELF has zero PT_LOAD program segments.")
	}
	if rep.EntryPoint == "" || rep.EntryPoint == "0x0" {
		addViolation(rep, "ELF003", "Kernel ELF entry point is 0x0.")
	}
	if opts.ExpectedArch != "" && !archMatches(rep.Arch, opts.ExpectedArch) {
		addViolation(rep, "ELF004", fmt.Sprintf("Architecture mismatch: binary is %s, expected %s.", rep.Arch, opts.ExpectedArch))
	}
	if opts.ExpectedEntryPref != "" {
		pref := normalizeHexPrefix(opts.ExpectedEntryPref)
		if !strings.HasPrefix(strings.ToLower(rep.EntryPoint), pref) {
			addViolation(rep, "ELF005", fmt.Sprintf("Entry point %s does not start with expected prefix %s.", rep.EntryPoint, pref))
		}
	}
	if opts.RequireStatic && rep.HasInterp {
		addViolation(rep, "ELF006", "Kernel ELF contains PT_INTERP dynamic loader (expected freestanding static binary).")
	}
	if !rep.HasTextSection {
		addViolation(rep, "ELF007", "Kernel ELF is missing a .text code section.")
	}
	if rep.QEMUBoot == "fail" {
		addViolation(rep, "ELF008", "QEMU boot smoke test failed.")
	}
}

func addViolation(rep *ArtifactReport, code, msg string) {
	rep.Violations = append(rep.Violations, CheckViolation{Code: code, Message: msg})
}

func archMatches(actual, expected string) bool {
	a := strings.ToLower(strings.TrimSpace(actual))
	e := strings.ToLower(strings.TrimSpace(expected))
	switch e {
	case "aarch64":
		e = "arm64"
	case "amd64":
		e = "x86_64"
	case "riscv":
		e = "riscv64"
	}
	return a == e
}

func isGPLCompatible(license string) bool {
	up := strings.ToUpper(strings.TrimSpace(license))
	return strings.Contains(up, "GPL")
}

func normalizeHexPrefix(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimPrefix(s, "0x")
	return "0x" + s
}
