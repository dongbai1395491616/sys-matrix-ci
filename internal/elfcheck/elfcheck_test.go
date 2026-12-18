package elfcheck

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// buildSyntheticKO constructs a minimal valid ELF64 ET_REL kernel module fixture for testing.
func buildSyntheticKO(t *testing.T, machine elf.Machine, modinfoEntries []string, includeThisModule bool) string {
	t.Helper()
	var shstr bytes.Buffer
	shstr.WriteByte(0)
	addStr := func(s string) uint32 {
		off := uint32(shstr.Len())
		shstr.WriteString(s)
		shstr.WriteByte(0)
		return off
	}

	modinfoName := addStr(".modinfo")
	thisModName := addStr(".gnu.linkonce.this_module")
	shstrName := addStr(".shstrtab")

	var modinfoBuf bytes.Buffer
	for _, entry := range modinfoEntries {
		modinfoBuf.WriteString(entry)
		modinfoBuf.WriteByte(0)
	}
	thisModData := make([]byte, 64)
	shstrData := shstr.Bytes()

	// Layout: 64B ELF header | .modinfo | optional .gnu.linkonce.this_module | .shstrtab | section headers
	modinfoOff := uint64(64)
	curOff := modinfoOff + uint64(modinfoBuf.Len())
	thisModOff := curOff
	if includeThisModule {
		curOff += uint64(len(thisModData))
	}
	shstrOff := curOff
	curOff += uint64(len(shstrData))
	if rem := curOff % 8; rem != 0 {
		curOff += 8 - rem
	}
	shOff := curOff

	sections := []elf.Section64{
		{}, // SHT_NULL
		{
			Name: modinfoName, Type: uint32(elf.SHT_PROGBITS),
			Off: modinfoOff, Size: uint64(modinfoBuf.Len()), Addralign: 1,
		},
	}
	shstrIdx := uint16(2)
	if includeThisModule {
		sections = append(sections, elf.Section64{
			Name: thisModName, Type: uint32(elf.SHT_PROGBITS), Flags: uint64(elf.SHF_WRITE | elf.SHF_ALLOC),
			Off: thisModOff, Size: uint64(len(thisModData)), Addralign: 8,
		})
		shstrIdx = 3
	}
	sections = append(sections, elf.Section64{
		Name: shstrName, Type: uint32(elf.SHT_STRTAB),
		Off: shstrOff, Size: uint64(len(shstrData)), Addralign: 1,
	})

	hdr := elf.Header64{
		Ident: [elf.EI_NIDENT]byte{
			0x7f, 'E', 'L', 'F',
			byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT),
		},
		Type:      uint16(elf.ET_REL),
		Machine:   uint16(machine),
		Version:   uint32(elf.EV_CURRENT),
		Shoff:     shOff,
		Ehsize:    64,
		Shentsize: 64,
		Shnum:     uint16(len(sections)),
		Shstrndx:  shstrIdx,
	}

	var out bytes.Buffer
	if err := binary.Write(&out, binary.LittleEndian, &hdr); err != nil {
		t.Fatal(err)
	}
	out.Write(modinfoBuf.Bytes())
	if includeThisModule {
		out.Write(thisModData)
	}
	out.Write(shstrData)
	for uint64(out.Len()) < shOff {
		out.WriteByte(0)
	}
	for i := range sections {
		if err := binary.Write(&out, binary.LittleEndian, &sections[i]); err != nil {
			t.Fatal(err)
		}
	}

	p := filepath.Join(t.TempDir(), "hello_kmod.ko")
	if err := os.WriteFile(p, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestInspectValidX86AndARM64Modules(t *testing.T) {
	el7KO := buildSyntheticKO(t, elf.EM_X86_64, []string{
		"vermagic=3.10.0-1160.119.1.el7.x86_64 SMP mod_unload modversions ",
		"license=GPL",
		"author=dong bai",
		"rhelversion=7.9",
		"depends=",
	}, true)

	rep, err := Inspect(el7KO, ExpectOptions{
		TargetName:           "centos7-x86_64",
		ExpectedArch:         "x86_64",
		ExpectedVermagicPref: "3.10.0-1160",
		RequireGPL:           true,
	})
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if !rep.Passed || rep.Arch != "x86_64" || rep.RHELVersion != "7.9" || !rep.HasThisModule {
		t.Fatalf("unexpected EL7 report: %+v", rep)
	}

	thorKO := buildSyntheticKO(t, elf.EM_AARCH64, []string{
		"vermagic=6.8.12-tegra SMP preempt mod_unload aarch64",
		"license=Dual MIT/GPL",
		"description=Jetson Thor sample kmod",
	}, true)

	thorRep, err := Inspect(thorKO, ExpectOptions{
		TargetName:           "jetson-thor-arm64",
		ExpectedArch:         "aarch64",
		ExpectedVermagicPref: "6.8.",
		RequireGPL:           true,
	})
	if err != nil {
		t.Fatalf("Inspect ARM64 failed: %v", err)
	}
	if !thorRep.Passed || thorRep.Arch != "arm64" {
		t.Fatalf("unexpected ARM64 report: %+v", thorRep)
	}
}

func TestInspectPolicyViolations(t *testing.T) {
	badKO := buildSyntheticKO(t, elf.EM_X86_64, []string{
		"vermagic=6.8.0-generic SMP",
		"license=Proprietary",
	}, false)

	rep, err := Inspect(badKO, ExpectOptions{
		ExpectedArch:         "arm64",
		ExpectedVermagicPref: "3.10.0-",
		RequireGPL:           true,
	})
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if rep.Passed || len(rep.Violations) != 4 {
		t.Fatalf("expected 4 violations (KMOD002/004/005/006), got passed=%v violations=%+v", rep.Passed, rep.Violations)
	}
}
