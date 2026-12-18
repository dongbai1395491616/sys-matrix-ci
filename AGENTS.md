# AGENTS.md

`kmod-matrix-ci` provides a zero-dependency Go ELF/modinfo verifier (`kmod-verify`), EOL-aware Docker build orchestration, and reusable GitHub Actions for cross-distro & ARM64 Linux kernel module CI (CentOS 7, Rocky 9, Ubuntu 24.04, Debian 11, Raspberry Pi, NVIDIA Jetson Orin & Thor).

## Always-On Invariants
- Keep every source file under 800 lines and every function under 100 lines with nesting depth <= 5.
- Never run legacy glibc 2.17 containers via GitHub Actions `container:`; invoke `docker run` from host runner with `HOST_UID`/`HOST_GID`.
- Keep `go.mod` dependency-free (Go stdlib `debug/elf` only) and ensure `examples/hello-kmod` compiles cleanly from Linux 3.10 through 6.12+.

## Verification Gate (Run Before Every Commit)
```bash
test -z "$(gofmt -l .)"
go vet ./...
go test -race -v ./...
asg scan . --fail-on low --max-slop-score 0
```
