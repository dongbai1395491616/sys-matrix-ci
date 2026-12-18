# AGENTS.md — sys-matrix-ci

## Scope
`sys-matrix-ci` is a zero-dependency Go ELF verifier (`cmd/sys-verify`) plus host-isolated Docker matrix CI engine for:
1. Linux kernel modules (`.ko`) across EOL & modern x86_64 distros (CentOS 7, Rocky 9, Ubuntu 24.04, Debian 11) and ARM64 SBC/Edge targets (Raspberry Pi, NVIDIA Jetson Thor / Orin).
2. Freestanding bare-metal, microkernel, and custom OS ELF images (`baremetal-arm64`, `baremetal-riscv64`) with headless QEMU UART boot smoke tests.

## Engineering Rules
- Keep Go code zero external dependencies (`go.mod` has no `require` lines, `CGO_ENABLED=0`).
- Every PR / push must pass `gofmt`, `go vet ./...`, `go test -race ./...`, `bash -n scripts/*.sh`, and `asg scan . --fail-on low --max-slop-score 0` (`100/100 S+`).
- Never run GitHub Actions Node steps directly inside EOL `centos:7` (`glibc 2.17`) containers; always isolate via host `docker run` from `ubuntu-24.04`.
