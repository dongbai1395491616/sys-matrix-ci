# Changelog

All notable changes to `sys-matrix-ci` will be documented in this file.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Fixed
- **Multi-Module Report Overwrite**: Write per-artifact `<stem>.verify.json` when a target compiles multiple `.ko` or `.elf` binaries in one directory, and update `sys-verify summary` to collect both `verify.json` and `*.verify.json`.
- **Entry-Point Prefix Normalization**: Normalize `--expect-entry` prefixes (`4008`, `0x4008`, `0X4008`) consistently when verifying bare-metal/microkernel ELFs.

### Added
- Unit test suite for `internal/report` (text/Markdown/JSON rendering, pipe-escaping, multi-module collection, SHA256 sums) plus expanded CLI and entry-point tests.
- Real PTY terminal recording (`docs/assets/demo-terminal.gif`) and verbatim `file` / `readelf -h -l` / QEMU `virt` UART boot verification logs in READMEs.
- `CHANGELOG.md`, `CONTRIBUTING.md`, and GitHub Issue/PR templates.

## [0.2.0] - 2026-12-18

### Changed
- Renamed project from `kmod-matrix-ci` to `sys-matrix-ci` and upgraded verifier binary to `sys-verify` supporting both Linux `.ko` (`ET_REL`) and freestanding microkernel / custom OS ELF (`ET_EXEC` / `ET_DYN`).

### Added
- `baremetal-arm64` and `baremetal-riscv64` target profiles with headless QEMU UART boot smoke tests.
- Real ARM64 freestanding microkernel reference (`examples/mini-microkernel`) with W^X `PT_LOAD` segments (`RX` + `RW`), PL011 UART0 output, and ARM PSCI `SYSTEM_OFF` shutdown verified live on QEMU `virt` Cortex-A72.

## [0.1.0] - 2026-12-18

### Added
- Initial release with 7 Linux `.ko` target profiles (CentOS 7 EOL `vault.centos.org` heal + Node 24 × glibc 2.17 isolation, Rocky 9, Ubuntu 24.04, Debian 11, Raspberry Pi ARM64, NVIDIA Jetson Thor / Orin) and pure-Go `debug/elf` verification.
