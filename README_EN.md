# 🧩 kmod-matrix-ci

**Cross-Distro EOL (CentOS 7 / Debian) + Modern x86_64 + ARM64 (Raspberry Pi / NVIDIA Jetson Orin & Thor) Linux Kernel Module CI Action, Pure-Go ELF/vermagic Verifier & Release Pipeline**

[![CI, Real 5-Target Kernel Matrix & Release](https://github.com/dongbai1395491616/kmod-matrix-ci/actions/workflows/ci.yml/badge.svg)](https://github.com/dongbai1395491616/kmod-matrix-ci/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](./LICENSE)
[![Go 1.23+](https://img.shields.io/badge/Go-1.23%2B-00ADD8.svg)](./go.mod)

[简体中文](./README.md) | **English**

<p align="center">
  <img src="./docs/assets/architecture.svg" alt="kmod-matrix-ci Architecture Overview" width="100%" />
</p>

## ✨ Why `kmod-matrix-ci`?

<p align="center">
  <img src="./docs/assets/glibc-isolation.svg" alt="Host-Isolated Docker Solving Node 24 vs glibc 2.17" width="100%" />
</p>

1. **Decouples GitHub Runner Node 24 from Legacy `glibc 2.17` Containers**: Orchestrates `docker run` from the `ubuntu-24.04` host with automatic `HOST_UID`/`HOST_GID` ownership restoration so CentOS 7.9 builds never crash on Node 24 `GLIBC_2.28 not found`.
2. **Automatic EOL Archive Repo Healing**: Rewrites dead CentOS 7 (`vault.centos.org`) and EOL Debian (`archive.debian.org`) repos automatically.
3. **Extensible Multi-Distro & Edge AI ARM64 Profiles**: Ships ready-to-run targets for `centos7-x86_64`, `debian11-x86_64`, `rocky9-x86_64`, `ubuntu2404-x86_64`, `rpi-arm64` (Raspberry Pi 4/5), `jetson-thor-arm64` (NVIDIA JetPack 7 / Linux 6.8 SBSA + custom L4T BSP hook), and `jetson-orin-arm64` (JetPack 6 / Linux 5.15).
4. **Zero-Dependency Go `debug/elf` Verifier (`kmod-verify`)**: Natively validates `ELF64 ET_REL`, `EM_X86_64`/`EM_AARCH64`, `.modinfo` (`vermagic`, `license`, `depends`), `.gnu.linkonce.this_module`, undefined kernel symbols, and produces unified Markdown matrix tables + `SHA256SUMS.txt`.
5. **Built-in Anti-Slop Quality Gate**: Integrates `dongbai1395491616/agent-slop-guard@v1.0.0` before kernel compilation.

<p align="center">
  <img src="./docs/assets/verify-matrix.svg" alt="kmod-verify 5-Target Matrix Verification Summary" width="100%" />
</p>

## 🚀 Quick Start

```yaml
jobs:
  kmod-ci:
    uses: dongbai1395491616/kmod-matrix-ci/.github/workflows/reusable-kmod-matrix.yml@v0.1.0
    with:
      targets: '["centos7-x86_64","rocky9-x86_64","ubuntu2404-x86_64","rpi-arm64","jetson-thor-arm64"]'
      module-path: "."
      artifact-prefix: "my-driver"
```

## 📄 License

Released under the **[MIT License](./LICENSE)**.
