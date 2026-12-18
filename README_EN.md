<div align="center">

# 🧩 sys-matrix-ci

**Cross-Distro Linux Kernel Module (`.ko`) & Bare-Metal Microkernel / Custom OS ELF Matrix CI**

[![CI & 6-Target Matrix](https://github.com/dongbai1395491616/sys-matrix-ci/actions/workflows/ci.yml/badge.svg)](https://github.com/dongbai1395491616/sys-matrix-ci/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/dongbai1395491616/sys-matrix-ci?color=2563eb)](https://github.com/dongbai1395491616/sys-matrix-ci/releases)
[![Go](https://img.shields.io/badge/Go-Zero_Dependencies-00ADD8?logo=go&logoColor=white)](go.mod)
[![Slop Guard](https://img.shields.io/badge/agent--slop--guard-100%2F100_S%2B-10b981)](https://github.com/dongbai1395491616/agent-slop-guard)
[![License: MIT](https://img.shields.io/badge/License-MIT-64748b.svg)](LICENSE)

[简体中文](README.md) · [English](README_EN.md)

</div>

---

`sys-matrix-ci` is a turnkey GitHub Action, reusable matrix workflow, and zero-dependency Go ELF verifier (`sys-verify`) engineered for **low-level systems software**:

1. **EOL & Modern Linux `.ko` Matrix**: Isolates legacy `centos:7` (`glibc 2.17`) via host `docker run` from `ubuntu-24.04` (avoiding GitHub Actions Node 24 crashes), heals dead `vault.centos.org` / Debian EOL repos automatically, and builds CentOS 7 (`3.10`), Rocky 9 (`5.14`), Ubuntu 24.04 (`6.8`), and Debian 11 (`5.10`) in parallel.
2. **ARM64 Edge & SBC Cross-Compilation**: Built-in cross-compile profiles for **Raspberry Pi 4/5 (`bcm2712_defconfig`)**, **NVIDIA Jetson Thor (JetPack 7 / Linux 6.8 SBSA)**, and **NVIDIA Jetson Orin (Linux 5.15)** with custom L4T BSP overrides.
3. **Microkernel & Custom Bare-Metal OS Pipelines**: Built-in `baremetal-arm64` and `baremetal-riscv64` freestanding profiles (`-ffreestanding -nostdlib`, linker scripts -> `.elf` + `.bin`) with **headless QEMU `virt` UART boot smoke tests**.
4. **Zero-Dep Go `debug/elf` Policy Gate (`sys-verify`)**: Verifies both Linux `.ko` modules (`.modinfo` vermagic, GPL compatibility, undefined symbols) and freestanding OS ELFs (`ET_EXEC`, entry point prefix, `PT_LOAD`, `.text`, zero `PT_INTERP`, QEMU boot assertion), then generates a unified Markdown summary table, `SHA256SUMS.txt`, and automated GitHub Releases.

<p align="center">
  <img src="docs/assets/architecture.svg" alt="sys-matrix-ci Architecture" width="100%"/>
</p>

## Host-Isolated Container Architecture

<p align="center">
  <img src="docs/assets/glibc-isolation.svg" alt="Node 24 vs glibc 2.17 isolation" width="100%"/>
</p>

## 9 Built-In Target Profiles

| Target Profile | Artifact Kind | Arch | Baseline | Use Case |
| :--- | :---: | :---: | :--- | :--- |
| `centos7-x86_64` | `kmod` | `x86_64` | CentOS 7.9 · Linux `3.10.0` (`vault.centos.org` heal) | Legacy CentOS 7 driver maintenance |
| `rocky9-x86_64` | `kmod` | `x86_64` | Rocky Linux 9 · Linux `5.14.0` | Enterprise RHEL 9 / Rocky / Alma drivers |
| `ubuntu2404-x86_64` | `kmod` | `x86_64` | Ubuntu 24.04 LTS · Linux `6.8.0` | Modern Ubuntu workstation / server |
| `debian11-x86_64` | `kmod` | `x86_64` | Debian 11 · Linux `5.10` | Debian edge / appliance |
| `rpi-arm64` | `kmod` | `arm64` | `raspberrypi/linux` · `bcm2712_defconfig` | Raspberry Pi 4 / 5 64-bit modules |
| `jetson-thor-arm64` | `kmod` | `arm64` | Linux `6.8` SBSA ARM64 (custom L4T BSP override) | **NVIDIA Jetson Thor** (JetPack 7 / R38+) |
| `jetson-orin-arm64` | `kmod` | `arm64` | Linux `5.15` ARM64 (custom L4T BSP override) | NVIDIA Jetson Orin (JetPack 6 / R36) |
| `baremetal-arm64` | `kernel-elf` | `arm64` | `aarch64-linux-gnu-gcc` freestanding + `qemu-system-aarch64` | **Microkernels & Custom ARM64 OSes** |
| `baremetal-riscv64` | `kernel-elf` | `riscv64` | `riscv64-linux-gnu-gcc` freestanding + `qemu-system-riscv64` | Custom RISC-V 64-bit OS / RTOS |

<p align="center">
  <img src="docs/assets/verify-matrix.svg" alt="sys-verify 6-target verification matrix" width="100%"/>
</p>

## Quick Start

### 1. Reusable Workflow (Linux Drivers)

```yaml
jobs:
  sys-matrix:
    uses: dongbai1395491616/sys-matrix-ci/.github/workflows/reusable-sys-matrix.yml@v0.2.0
    with:
      targets-json: '["centos7-x86_64","rocky9-x86_64","ubuntu2404-x86_64","rpi-arm64","jetson-thor-arm64"]'
      source-path: "."
      artifact-prefix: "my-driver"
      extra-files: "LICENSE README.md"
```

### 2. Composite Action (Bare-Metal ARM64 Microkernel / Custom OS + QEMU Boot)

See the working reference kernel in [examples/mini-microkernel](examples/mini-microkernel):

```yaml
- name: Build & QEMU-boot ARM64 microkernel
  uses: dongbai1395491616/sys-matrix-ci@v0.2.0
  with:
    target: baremetal-arm64
    source-path: examples/mini-microkernel
    artifact-prefix: mini-microkernel
    expect-entry-prefix: "0x4008"
    require-static: "true"
    qemu-boot-test: "true"
    qemu-expect: "ARM64 freestanding boot OK"
```

### 3. Local CLI (`sys-verify`)

```bash
CGO_ENABLED=0 go build -ldflags "-s -w" -o sys-verify ./cmd/sys-verify
sys-verify inspect hello_kmod.ko --kind kmod --expect-arch x86_64 --expect-vermagic "3.10.0-" --require-gpl
sys-verify inspect mini_microkernel.elf --kind kernel-elf --expect-arch arm64 --expect-entry 0x4008 --qemu-status pass
sys-verify summary --in dist --markdown-out dist/MATRIX_SUMMARY.md --sha256-out dist/SHA256SUMS.txt
```

## License

[MIT](LICENSE)
