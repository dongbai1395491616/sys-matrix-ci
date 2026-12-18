# 🧩 kmod-matrix-ci

**Linux 内核模块（`.ko`）跨老旧 EOL 发行版 + 现代 x86_64 + 嵌入式/Edge AI ARM64（树莓派 / NVIDIA Jetson Orin & Thor）全自动矩阵构建、ELF/vermagic 校验与发版 GitHub Action**

[![CI, Real 5-Target Kernel Matrix & Release](https://github.com/dongbai1395491616/kmod-matrix-ci/actions/workflows/ci.yml/badge.svg)](https://github.com/dongbai1395491616/kmod-matrix-ci/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](./LICENSE)
[![Go 1.23+](https://img.shields.io/badge/Go-1.23%2B-00ADD8.svg)](./go.mod)
[![Kernel Matrix](https://img.shields.io/badge/Linux-3.10%20--%206.12%2B-2563EB.svg)](#内置目标矩阵-profiles)
[![ARM64 Ready](https://img.shields.io/badge/ARM64-RPi%20%7C%20Jetson%20Orin%20%26%20Thor-059669.svg)](#arm64-边缘计算与开发板扩展树莓派--nvidia-jetson-thor)

**简体中文** | [English](./README_EN.md)

<p align="center">
  <img src="./docs/assets/architecture.svg" alt="kmod-matrix-ci Architecture Overview" width="100%" />
</p>

---

## 🎯 解决什么真实痛点？

写 Linux 内核模块 / 网卡与外设驱动时，最痛苦的不是写 C 代码，而是**在 GitHub Actions 里把同一个 `.ko` 模块稳定编译覆盖到老旧生产服务器（CentOS 7.9 / 老 Debian）与 ARM64 边缘开发板（树莓派 4/5、NVIDIA Jetson Orin / Jetson Thor）**：

<p align="center">
  <img src="./docs/assets/glibc-isolation.svg" alt="Host-Isolated Docker Solving Node 24 vs glibc 2.17" width="100%" />
</p>

1. **彻底规避 Node 24 与老容器 `glibc 2.17` 冲突**：GitHub Runner 强制使用 Node 24（要求 `glibc >= 2.28`），在 YAML 里直接写 `container: centos:7` 会立刻崩溃。`kmod-matrix-ci` 采用 **宿主机 `ubuntu-24.04` 调度隔离 `docker run` + `HOST_UID/HOST_GID` 权限回写**，彻底解耦 Runner 运行时与目标容器环境。
2. **自动修复 EOL 归档软件源**：内置 `scripts/fix-eol-repos.sh`，自动把失效的 CentOS 7 `mirrorlist.centos.org` 切换至 `https://vault.centos.org`，并在老 Debian 源过期时自动回退至 `archive.debian.org`。
3. **纯 Go `debug/elf` 跨架构 `.ko` 二进制校验门禁（`kmod-verify`）**：零外部依赖原生解析 `.ko` 的 ELF 头（`ET_REL`、`EM_X86_64` / `EM_AARCH64`）、`.modinfo`（`vermagic`、`license`、`depends`、`rhelversion`）、`.gnu.linkonce.this_module` 与未定义内核符号，自动生成 Markdown 矩阵总表与 `SHA256SUMS.txt`。
4. **内置质量闭环**：可复用工作流原生集成 [`dongbai1395491616/agent-slop-guard@v1.0.0`](https://github.com/dongbai1395491616/agent-slop-guard)，在编译驱动前自动拦下代码坏味道。

<p align="center">
  <img src="./docs/assets/verify-matrix.svg" alt="kmod-verify 5-Target Matrix Verification Summary" width="100%" />
</p>

---

## 📦 内置目标矩阵 Profiles

| Profile 名称 | 目标系统 / 硬件 | 目标架构 | 内核基线 | 关键特性 |
| :--- | :--- | :---: | :--- | :--- |
| `centos7-x86_64` | CentOS 7.9 / RHEL 7.9 (EOL) | `x86_64` | `3.10.0-1160.el7` | `vault.centos.org` 自动修复 + glibc 2.17 隔离 |
| `debian11-x86_64` | Debian 11 Bullseye | `x86_64` | `5.10.x-amd64` | `archive.debian.org` 失效兜底 |
| `rocky9-x86_64` | Rocky Linux 9 / RHEL 9 | `x86_64` | `5.14.0 EL9` | 现代企业级服务器内核 |
| `ubuntu2404-x86_64` | Ubuntu 24.04 LTS | `x86_64` | `6.8.0-generic` | 主流现代服务器内核 |
| `rpi-arm64` | Raspberry Pi 4 / Pi 5 (64-bit) | `arm64` | `6.6 / 6.12` | `bcm2712_defconfig` / `bcm2711_defconfig` 交叉编译 |
| `jetson-thor-arm64` | **NVIDIA Jetson Thor (JetPack 7 / L4T R38+)** | `arm64` | `6.8.x` SBSA | 开箱 SBSA 6.8 交叉编译 + 支持自定义 L4T BSP 内核源 |
| `jetson-orin-arm64` | **NVIDIA Jetson Orin (JetPack 6 / L4T R36)** | `arm64` | `5.15.x` | 开箱 5.15 基线 + 支持自定义 L4T BSP 内核源 |

---

## 🚀 快速接入你的内核驱动仓

### 方式 1：一行调用 Reusable Workflow（推荐，全矩阵 + `asg` 门禁 + 自动发 Release）

在你的驱动仓库创建 `.github/workflows/kmod-ci.yml`（例如适配 [`centos7-wifi-driver`](https://github.com/dongbai1395491616/centos7-wifi-driver) 或树莓派/Jetson 驱动）：

```yaml
name: Cross-Distro & ARM64 Kernel Module CI
on:
  push:
    branches: [ main ]
    tags: [ "v*" ]
  pull_request:

permissions:
  contents: write

jobs:
  kmod-ci:
    uses: dongbai1395491616/kmod-matrix-ci/.github/workflows/reusable-kmod-matrix.yml@v0.1.0
    with:
      targets: '["centos7-x86_64","rocky9-x86_64","ubuntu2404-x86_64","rpi-arm64","jetson-thor-arm64"]'
      module-path: "."
      artifact-prefix: "my-driver"
      extra-files: "LICENSE README.md"
      enable-slop-guard: true
      publish-release: true
```

### 方式 2：直接调用 Composite Action（适合自定义矩阵或定制 BSP 参数）

```yaml
jobs:
  build-kmod:
    runs-on: ubuntu-24.04
    strategy:
      fail-fast: false
      matrix:
        target: [centos7-x86_64, rocky9-x86_64, ubuntu2404-x86_64, rpi-arm64, jetson-thor-arm64]
    steps:
      - uses: actions/checkout@v4
      - uses: dongbai1395491616/kmod-matrix-ci@v0.1.0
        with:
          target: ${{ matrix.target }}
          module-path: "."
          artifact-prefix: "my-driver"
          require-gpl: "true"
```

---

## 🤖 ARM64 边缘计算与开发板扩展（树莓派 & NVIDIA Jetson Thor）

- **切换树莓派 4 vs 树莓派 5**：`rpi-arm64` 默认使用 Pi 5 的 `bcm2712_defconfig`，传入 `kernel-defconfig: "bcm2711_defconfig"` 即可切到 Pi 4。
- **接入 NVIDIA Jetson Thor / Orin 官方 L4T BSP 内核源**：只需额外传入 `kernel-src-url`（支持 `.tar.bz2` / `.tbz2` / `.tar.xz` 或 Git 仓库）和 `kernel-defconfig: "tegra_defconfig"`，即可用同一套流水线编译并验证出精确匹配板卡运行内核 `vermagic` 的 `aarch64` `.ko` 驱动：

```yaml
- uses: dongbai1395491616/kmod-matrix-ci@v0.1.0
  with:
    target: jetson-thor-arm64
    kernel-src-url: "https://your-mirror/jetson-thor-l4t-r38-kernel-src.tbz2"
    kernel-defconfig: "tegra_defconfig"
    expect-vermagic-prefix: "6.8."
```

---

## 🔍 独立使用 `kmod-verify`（零依赖 Go CLI）

你也可以从 [GitHub Releases](https://github.com/dongbai1395491616/kmod-matrix-ci/releases) 下载 `kmod-verify` 静态二进制，在本地或自建 CI 中离线校验任意 `.ko`（即使在 macOS/Windows 上也能跨平台解析 `x86_64` 与 `arm64` 的 Linux `.ko`）：

```bash
# 校验单个 .ko 的架构、vermagic 与 GPL 协议
kmod-verify inspect dist/jetson-thor-arm64/hello_kmod.ko \
  --target jetson-thor-arm64 \
  --expect-arch arm64 \
  --expect-vermagic 6.8. \
  --require-gpl

# 汇总整个 dist/ 矩阵产物并生成 Markdown 报告与 SHA256SUMS.txt
kmod-verify summary --in dist --markdown-out MATRIX_SUMMARY.md --sha256-out SHA256SUMS.txt
```

## 📄 开源协议

基于 **[MIT License](./LICENSE)** 开源。
