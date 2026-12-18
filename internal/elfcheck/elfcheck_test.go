package elfcheck

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func buildSyntheticKmod(t *testing.T, machine elf.Machine, modinfoPairs []string, withThisModule bool) string {
	t.Helper()
	var modinfoBuf bytes.Buffer
	for _, kv := range modinfoPairs {
		modinfoBuf.WriteString(kv)
		modinfoBuf.WriteByte(0)
	}

	var shstr bytes.Buffer
	shstr.WriteByte(0)
	offShstr := uint32(shstr.Len())
	shstr.WriteString(".shstrtab\x00")
	offModinfo := uint32(shstr.Len())
	shstr.WriteString(".modinfo\x00")
	offThisMod := uint32(shstr.Len())
	shstr.WriteString(".gnu.linkonce.this_module\x00")

	const ehdrSize = 64
	const shdrSize = 64

	modinfoOff := uint64(ehdrSize)
	thisModOff := modinfoOff + uint64(modinfoBuf.Len())
	thisModData := []byte{1, 2, 3, 4}
	shstrOff := thisModOff
	if withThisModule {
		shstrOff += uint64(len(thisModData))
	}
	shTableOff := shstrOff + uint64(shstr.Len())

	sections := []elf.Section64{
		{},
		{Name: offShstr, Type: uint32(elf.SHT_STRTAB), Off: shstrOff, Size: uint64(shstr.Len())},
		{Name: offModinfo, Type: uint32(elf.SHT_PROGBITS), Off: modinfoOff, Size: uint64(modinfoBuf.Len())},
	}
	if withThisModule {
		sections = append(sections, elf.Section64{
			Name: offThisMod, Type: uint32(elf.SHT_PROGBITS), Off: thisModOff, Size: uint64(len(thisModData)),
		})
	}

	hdr := elf.Header64{
		Ident: [elf.EI_NIDENT]byte{
			0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT),
		},
		Type:      uint16(elf.ET_REL),
		Machine:   uint16(machine),
		Version:   uint32(elf.EV_CURRENT),
		Shoff:     shTableOff,
		Ehsize:    ehdrSize,
		Shentsize: shdrSize,
		Shnum:     uint16(len(sections)),
		Shstrndx:  1,
	}

	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, &hdr)
	out.Write(modinfoBuf.Bytes())
	if withThisModule {
		out.Write(thisModData)
	}
	out.Write(shstr.Bytes())
	for _, s := range sections {
		_ = binary.Write(&out, binary.LittleEndian, &s)
	}

	path := filepath.Join(t.TempDir(), "sample_drv.ko")
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatalf("write synthetic ko: %v", err)
	}
	return path
}

func buildSyntheticKernelELF(t *testing.T, machine elf.Machine, entry uint64, withInterp bool) string {
	t.Helper()
	var shstr bytes.Buffer
	shstr.WriteByte(0)
	offShstr := uint32(shstr.Len())
	shstr.WriteString(".shstrtab\x00")
	offText := uint32(shstr.Len())
	shstr.WriteString(".text\x00")

	const ehdrSize = 64
	const phdrSize = 56
	const shdrSize = 64

	progs := []elf.Prog64{
		{Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_R | elf.PF_X), Off: 0x100, Vaddr: entry, Paddr: entry, Filesz: 16, Memsz: 4096, Align: 0x1000},
	}
	if withInterp {
		progs = append(progs, elf.Prog64{Type: uint32(elf.PT_INTERP), Off: 0x100, Filesz: 8, Memsz: 8})
	}

	phOff := uint64(ehdrSize)
	textOff := phOff + uint64(len(progs)*phdrSize)
	textData := []byte{0x1f, 0x20, 0x03, 0xd5, 0x1f, 0x20, 0x03, 0xd5}
	shstrOff := textOff + uint64(len(textData))
	shOff := shstrOff + uint64(shstr.Len())

	sections := []elf.Section64{
		{},
		{Name: offShstr, Type: uint32(elf.SHT_STRTAB), Off: shstrOff, Size: uint64(shstr.Len())},
		{Name: offText, Type: uint32(elf.SHT_PROGBITS), Flags: uint64(elf.SHF_ALLOC | elf.SHF_EXECINSTR), Addr: entry, Off: textOff, Size: uint64(len(textData))},
	}

	hdr := elf.Header64{
		Ident: [elf.EI_NIDENT]byte{
			0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT),
		},
		Type:      uint16(elf.ET_EXEC),
		Machine:   uint16(machine),
		Version:   uint32(elf.EV_CURRENT),
		Entry:     entry,
		Phoff:     phOff,
		Shoff:     shOff,
		Ehsize:    ehdrSize,
		Phentsize: phdrSize,
		Phnum:     uint16(len(progs)),
		Shentsize: shdrSize,
		Shnum:     uint16(len(sections)),
		Shstrndx:  1,
	}

	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, &hdr)
	for _, p := range progs {
		_ = binary.Write(&out, binary.LittleEndian, &p)
	}
	out.Write(textData)
	out.Write(shstr.Bytes())
	for _, s := range sections {
		_ = binary.Write(&out, binary.LittleEndian, &s)
	}

	path := filepath.Join(t.TempDir(), "mini_microkernel.elf")
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatalf("write synthetic kernel elf: %v", err)
	}
	return path
}

func TestInspectValidKmodTargets(t *testing.T) {
	c7 := buildSyntheticKmod(t, elf.EM_X86_64, []string{
		"vermagic=3.10.0-1160.119.1.el7.x86_64 SMP mod_unload modversions",
		"license=GPL",
		"rhelversion=7.9",
	}, true)

	rep, err := Inspect(c7, ExpectOptions{
		TargetName:           "centos7-x86_64",
		ExpectedArch:         "x86_64",
		ExpectedVermagicPref: "3.10.0-",
		RequireGPL:           true,
	})
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if !rep.Passed || rep.Kind != KindKmod || rep.Arch != "x86_64" {
		t.Fatalf("expected valid kmod pass, got %+v", rep)
	}
}

func TestInspectValidBareMetalKernelELF(t *testing.T) {
	armELF := buildSyntheticKernelELF(t, elf.EM_AARCH64, 0x40080000, false)
	rep, err := Inspect(armELF, ExpectOptions{
		TargetName:        "baremetal-arm64",
		Kind:              KindAuto,
		ExpectedArch:      "aarch64",
		ExpectedEntryPref: "0x4008",
		RequireStatic:     true,
		QEMUStatus:        "pass",
	})
	if err != nil {
		t.Fatalf("Inspect arm64 kernel-elf failed: %v", err)
	}
	if !rep.Passed || rep.Kind != KindKernelELF || rep.Arch != "arm64" || rep.EntryPoint != "0x40080000" {
		t.Fatalf("expected valid arm64 kernel-elf pass, got %+v", rep)
	}

	rvELF := buildSyntheticKernelELF(t, elf.EM_RISCV, 0x80200000, false)
	rvRep, err := Inspect(rvELF, ExpectOptions{
		TargetName:        "baremetal-riscv64",
		Kind:              KindKernelELF,
		ExpectedArch:      "riscv64",
		ExpectedEntryPref: "0x8020",
		RequireStatic:     true,
	})
	if err != nil || !rvRep.Passed || rvRep.Arch != "riscv64" {
		t.Fatalf("expected valid riscv64 kernel-elf pass, got rep=%+v err=%v", rvRep, err)
	}
}

func TestInspectViolations(t *testing.T) {
	badKo := buildSyntheticKmod(t, elf.EM_X86_64, []string{
		"vermagic=6.8.0-generic SMP",
		"license=Proprietary",
	}, false)
	rep, err := Inspect(badKo, ExpectOptions{
		ExpectedArch:         "arm64",
		ExpectedVermagicPref: "3.10.0-",
		RequireGPL:           true,
	})
	if err != nil || rep.Passed || len(rep.Violations) < 4 {
		t.Fatalf("expected >=4 kmod violations, got %+v (err=%v)", rep, err)
	}

	badELF := buildSyntheticKernelELF(t, elf.EM_X86_64, 0x40080000, true)
	elfRep, err := Inspect(badELF, ExpectOptions{
		Kind:              KindKernelELF,
		ExpectedArch:      "arm64",
		ExpectedEntryPref: "0x8020",
		RequireStatic:     true,
		QEMUStatus:        "fail",
	})
	if err != nil || elfRep.Passed || len(elfRep.Violations) < 4 {
		t.Fatalf("expected >=4 kernel-elf violations, got %+v (err=%v)", elfRep, err)
	}
}

func TestExpectedEntryHexNormalization(t *testing.T) {
	armELF := buildSyntheticKernelELF(t, elf.EM_AARCH64, 0x40080000, false)
	for _, pref := range []string{"4008", "0x4008", "0X40080000"} {
		rep, err := Inspect(armELF, ExpectOptions{
			Kind:              KindKernelELF,
			ExpectedArch:      "arm64",
			ExpectedEntryPref: pref,
			RequireStatic:     true,
		})
		if err != nil || !rep.Passed {
			t.Fatalf("expected prefix %q to match 0x40080000, got rep=%+v err=%v", pref, rep, err)
		}
	}
}
