// Package cli implements the sys-verify command-line interface.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dongbai1395491616/sys-matrix-ci/internal/elfcheck"
	"github.com/dongbai1395491616/sys-matrix-ci/internal/report"
	"github.com/dongbai1395491616/sys-matrix-ci/internal/version"
)

const usageText = `sys-verify — Pure-Go ELF verifier for Linux kernel modules (.ko) and bare-metal/microkernel OS ELFs

Usage:
  sys-verify inspect <binary.ko|kernel.elf> [flags]   Inspect ELF headers, .modinfo / PT_LOAD segments, and policy gates
  sys-verify summary --in <dist-dir> [flags]          Aggregate multi-target verify.json files into Markdown & SHA256SUMS
  sys-verify version                                  Print version
  sys-verify help                                     Show this help
`

// Run executes the sys-verify CLI and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	switch args[0] {
	case "inspect":
		return runInspect(args[1:], stdout, stderr)
	case "summary":
		return runSummary(args[1:], stdout, stderr)
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "sys-verify %s\n", version.Version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	default:
		fmt.Fprintf(stderr, "Unknown subcommand %q. Run 'sys-verify help'.\n", args[0])
		return 2
	}
}

func runInspect(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.SetOutput(stderr)
	target := fs.String("target", "", "Matrix target profile label (e.g. centos7-x86_64, jetson-thor-arm64, baremetal-arm64).")
	kind := fs.String("kind", "auto", "Artifact kind: auto, kmod, kernel-elf.")
	expectArch := fs.String("expect-arch", "", "Expected ELF architecture (x86_64, arm64, riscv64).")
	expectVermagic := fs.String("expect-vermagic", "", "Required vermagic prefix (kmod only).")
	requireGPL := fs.Bool("require-gpl", false, "Fail if module license is not GPL-compatible (kmod only).")
	expectEntry := fs.String("expect-entry", "", "Required entry point hex prefix (kernel-elf only, e.g. 0x4008).")
	requireStatic := fs.Bool("require-static", true, "Fail if kernel-elf contains PT_INTERP dynamic linker.")
	qemuStatus := fs.String("qemu-status", "", "Recorded QEMU boot test result: pass, fail, skipped.")
	jsonOut := fs.String("json-out", "", "Write verify JSON report to file.")
	infoOut := fs.String("info-out", "", "Write human-readable inspection text to file.")
	modinfoOut := fs.String("modinfo-out", "", "Alias for --info-out.")
	format := fs.String("format", "text", "Stdout format: text, json, markdown.")

	valFlags := map[string]bool{
		"target": true, "kind": true, "expect-arch": true, "expect-vermagic": true,
		"expect-entry": true, "qemu-status": true, "json-out": true,
		"info-out": true, "modinfo-out": true, "format": true,
	}
	if err := fs.Parse(reorderFlags(args, valFlags)); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "Error: path to .ko or kernel ELF binary is required.")
		return 2
	}

	rep, err := elfcheck.Inspect(fs.Arg(0), elfcheck.ExpectOptions{
		TargetName:           *target,
		Kind:                 *kind,
		ExpectedArch:         *expectArch,
		ExpectedVermagicPref: *expectVermagic,
		RequireGPL:           *requireGPL,
		ExpectedEntryPref:    *expectEntry,
		RequireStatic:        *requireStatic,
		QEMUStatus:           *qemuStatus,
	})
	if err != nil {
		fmt.Fprintf(stderr, "Inspect error: %v\n", err)
		return 1
	}

	textOutPath := *infoOut
	if textOutPath == "" {
		textOutPath = *modinfoOut
	}
	if err := writeInspectArtifacts(rep, *jsonOut, textOutPath); err != nil {
		fmt.Fprintf(stderr, "Write artifact error: %v\n", err)
		return 1
	}

	if code := printInspectResult(rep, strings.ToLower(*format), stdout, stderr); code != 0 {
		return code
	}
	if !rep.Passed {
		return 1
	}
	return 0
}

func writeInspectArtifacts(rep *elfcheck.ArtifactReport, jsonOut, textOut string) error {
	if jsonOut != "" {
		js, err := report.RenderJSON(rep)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(jsonOut), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(jsonOut, []byte(js), 0o644); err != nil {
			return err
		}
	}
	if textOut != "" {
		if err := os.MkdirAll(filepath.Dir(textOut), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(textOut, []byte(report.RenderInspectText(rep)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func printInspectResult(rep *elfcheck.ArtifactReport, format string, stdout, stderr io.Writer) int {
	switch format {
	case "json":
		js, err := report.RenderJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "JSON error: %v\n", err)
			return 1
		}
		fmt.Fprint(stdout, js)
	case "markdown":
		fmt.Fprint(stdout, report.RenderMatrixMarkdown([]*elfcheck.ArtifactReport{rep}))
	default:
		fmt.Fprint(stdout, report.RenderInspectText(rep))
	}
	return 0
}

func runSummary(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("summary", flag.ContinueOnError)
	fs.SetOutput(stderr)
	inDir := fs.String("in", "dist", "Directory containing per-target verify.json and artifacts.")
	mdOut := fs.String("markdown-out", "", "Optional output path for Markdown summary table.")
	shaOut := fs.String("sha256-out", "", "Optional output path for SHA256SUMS.txt.")
	format := fs.String("format", "markdown", "Output format: markdown, json.")

	valFlags := map[string]bool{"in": true, "markdown-out": true, "sha256-out": true, "format": true}
	if err := fs.Parse(reorderFlags(args, valFlags)); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	reports, err := report.CollectVerifyReports(*inDir)
	if err != nil {
		fmt.Fprintf(stderr, "Collect reports error: %v\n", err)
		return 1
	}

	md := report.RenderMatrixMarkdown(reports)
	if *mdOut != "" {
		if err := os.WriteFile(*mdOut, []byte(md), 0o644); err != nil {
			fmt.Fprintf(stderr, "Write markdown error: %v\n", err)
			return 1
		}
	}
	if *shaOut != "" {
		sums, err := report.ComputeSHA256Sums(*inDir)
		if err != nil {
			fmt.Fprintf(stderr, "Compute SHA256 error: %v\n", err)
			return 1
		}
		if err := os.WriteFile(*shaOut, []byte(sums), 0o644); err != nil {
			fmt.Fprintf(stderr, "Write SHA256SUMS error: %v\n", err)
			return 1
		}
	}

	if strings.ToLower(*format) == "json" {
		js, err := report.RenderJSON(reports)
		if err != nil {
			fmt.Fprintf(stderr, "JSON error: %v\n", err)
			return 1
		}
		fmt.Fprint(stdout, js)
	} else {
		fmt.Fprint(stdout, md)
	}
	for _, r := range reports {
		if !r.Passed {
			return 1
		}
	}
	return 0
}

func reorderFlags(args []string, valueFlags map[string]bool) []string {
	var flagsOut, posOut []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			posOut = append(posOut, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flagsOut = append(flagsOut, arg)
			if !strings.Contains(arg, "=") {
				name := strings.TrimLeft(arg, "-")
				if valueFlags[name] && i+1 < len(args) {
					i++
					flagsOut = append(flagsOut, args[i])
				}
			}
		} else {
			posOut = append(posOut, arg)
		}
	}
	return append(flagsOut, posOut...)
}
