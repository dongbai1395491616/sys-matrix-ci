<div align="center">

# 🧩 sys-matrix-ci

**跨老旧 EOL 发行版 + ARM64（树莓派 / NVIDIA Jetson Thor）+ 微内核 / 自制裸机 OS 的底层系统自动化构建与 ELF 校验流水线**

[![CI & 6-Target Matrix](https://github.com/dongbai1395491616/sys-matrix-ci/actions/workflows/ci.yml/badge.svg)](https://github.com/dongbai1395491616/sys-matrix-ci/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/dongbai1395491616/sys-matrix-ci?color=2563eb)](https://github.com/dongbai1395491616/sys-matrix-ci/releases)
[![Go](https://img.shields.io/badge/Go-Zero_Dependencies-00ADD8?logo=go&logoColor=white)](go.mod)
[![Slop Guard](https://img.shields.io/badge/agent--slop--guard-100%2F100_S%2B-10b981)](https://github.com/dongbai1395491616/agent-slop-guard)
[![License: MIT](https://img.shields.io/badge/License-MIT-64748b.svg)](LICENSE)

[简体中文](README.md) · [English](README_EN.md)

</div>

---

`sys-matrix-ci` 不是通用前端/Python CI 模板，而是专为 **Linux 内核模块（`.ko`）与裸机微内核 / 自制操作系统（`ET_EXEC` ELF）** 打造的开箱即用 GitHub Action、可复用矩阵工作流与零依赖纯 Go ELF 校验器（`sys-verify`）。

一次 `git push` 或打 `v*` Tag，即可在云端并行完成：
1. **老旧 EOL + 现代 x86_64 Linux 驱动矩阵**：自动规避 GitHub Runner Node 24 × `centos:7` (`glibc 2.17`) 崩溃冲突、自动修复 `vault.centos.org` / Debian archive EOL 归档源，并行实编 CentOS 7 (`3.10`) + Rocky 9 (`5.14`) + Ubuntu 24.04 (`6.8`) + Debian 11 (`5.10`)；
2. **ARM64 边缘板卡交叉编译**：原生支持 **树莓派（Raspberry Pi 4/5 `bcm2712_defconfig`）** 与 **NVIDIA Jetson Thor（JetPack 7 / Linux 6.8 SBSA）/ Jetson Orin**，并可一键传入官方 L4T BSP 内核源码；
3. **微内核 / 自制裸机 OS 构建与 QEMU 启动冒烟测试**：内置 `baremetal-arm64` 与 `baremetal-riscv64` 裸机 profile（`-ffreestanding -nostdlib` + 链接脚本 -> `.elf` / `.bin`），并可在容器内直接拉起 `qemu-system-aarch64` 校验 PL011 UART 串口启动日志；
4. **纯 Go `debug/elf` 确定性门禁 + 自动发版**：零外部工具依赖校验 `.ko`（`vermagic`、GPL 许可、`UND` 符号）与裸机 OS ELF（入口地址、`PT_LOAD` 段、禁止 `PT_INTERP` 动态加载器、QEMU 启动断言），汇总 Markdown 矩阵、生成 `SHA256SUMS.txt` 并内置 [agent-slop-guard](https://github.com/dongbai1395491616/agent-slop-guard) 质量门禁。

<p align="center">
  <img src="docs/assets/architecture.svg" alt="sys-matrix-ci 端到端架构图" width="100%"/>
</p>

---

## 为什么做宿主机隔离（Node 24 × glibc 2.17 避坑）

GitHub Actions 已强制将 Runner 内置动作运行于 Node 24（要求 `glibc >= 2.28`）。直接在 workflow 中写 `container: centos:7` 会导致 `actions/checkout` 等步骤当场报 `GLIBC_2.28 not found`，且官方 `mirrorlist.centos.org` 早已下线。

`sys-matrix-ci` 采用 **宿主机（`ubuntu-24.04`）运行 Node/Go 校验 + `docker run` 隔离编译容器 + 自动还原文件属主** 的双层架构，把老旧 EOL 容器与现代 ARM64/QEMU 工具链统一在一套简洁模型下：

<p align="center">
  <img src="docs/assets/glibc-isolation.svg" alt="Node 24 与 glibc 2.17 隔离对比图" width="100%"/>
</p>

---

## 支持的 9 套目标 Profile

| Target Profile | 类型 (`kind`) | 架构 | 内核 / 工具链基线 | 典型用途 |
| :--- | :---: | :---: | :--- | :--- |
| `centos7-x86_64` | `kmod` | `x86_64` | CentOS 7.9 · Linux `3.10.0` (自动修复 `vault.centos.org`) | 政企/实验室老旧 CentOS 7 驱动维护 |
| `rocky9-x86_64` | `kmod` | `x86_64` | Rocky Linux 9 · Linux `5.14.0` | RHEL 9 / Rocky / AlmaLinux 驱动 |
| `ubuntu2404-x86_64` | `kmod` | `x86_64` | Ubuntu 24.04 LTS · Linux `6.8.0` | 现代桌面/云主机内核驱动 |
| `debian11-x86_64` | `kmod` | `x86_64` | Debian 11 · Linux `5.10` (支持 EOL 归档源修复) | 工业网关 / 老 Debian 服务器 |
| `rpi-arm64` | `kmod` | `arm64` | `raspberrypi/linux` · `bcm2712_defconfig` | 树莓派 4 / 5 64 位内核模块 |
| `jetson-thor-arm64` | `kmod` | `arm64` | Linux `6.8` SBSA ARM64（支持覆盖 NVIDIA L4T BSP） | **NVIDIA Jetson Thor**（JetPack 7 / L4T R38+） |
| `jetson-orin-arm64` | `kmod` | `arm64` | Linux `5.15` ARM64（支持覆盖 NVIDIA L4T BSP） | NVIDIA Jetson Orin（JetPack 6 / L4T R36） |
| `baremetal-arm64` | `kernel-elf` | `arm64` | `aarch64-linux-gnu-gcc` 裸机 + `qemu-system-aarch64` (`virt`) | **微内核 / 自制 ARM64 OS**（面向 Thor/RPi/QEMU） |
| `baremetal-riscv64` | `kernel-elf` | `riscv64` | `riscv64-linux-gnu-gcc` 裸机 + `qemu-system-riscv64` (`virt`) | 自制 RISC-V 64 位操作系统 / RTOS |

<p align="center">
  <img src="docs/assets/verify-matrix.svg" alt="sys-verify 6 平台统一 ELF 校验矩阵" width="100%"/>
</p>

---

## 快速接入

### 场景一：Linux 驱动仓（一次打 Tag 并行出 5 平台 `.ko` + 自动 Release）

在你的驱动仓库新增 `.github/workflows/release.yml`（例如 `centos7-wifi-driver` 这类驱动仓）：

```yaml
name: Build & Release Linux Driver Matrix

on:
  push:
    branches: [ main ]
    tags: [ "v*" ]

permissions:
  contents: write

jobs:
  sys-matrix:
    uses: dongbai1395491616/sys-matrix-ci/.github/workflows/reusable-sys-matrix.yml@v0.2.0
    with:
      targets-json: '["centos7-x86_64","rocky9-x86_64","ubuntu2404-x86_64","rpi-arm64","jetson-thor-arm64"]'
      source-path: "."
      artifact-prefix: "my-driver"
      extra-files: "LICENSE README.md"
      require-gpl: true
      run-slop-guard: true
      publish-release-on-tag: true
```

### 场景二：微内核 / 自制 ARM64 操作系统（交叉编译 + ELF 静态门禁 + QEMU 串口启动测试）

本仓内置真实可启动示例 [examples/mini-microkernel](examples/mini-microkernel)（`_start` 汇编清零 `.bss` + PL011 UART0 串口输出 + ARM PSCI `SYSTEM_OFF` 优雅关机），直接调用 Composite Action 即可接入：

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

### 场景三：为 NVIDIA Jetson Thor 接入官方 L4T BSP 内核树

默认 `jetson-thor-arm64` 使用 Linux `6.8` ARM64 SBSA 基线；如需针对特定 JetPack / L4T 版本精确对齐符号表，直接通过 `kernel-src-url` 与 `kernel-defconfig` 覆盖即可：

```yaml
- uses: dongbai1395491616/sys-matrix-ci@v0.2.0
  with:
    target: jetson-thor-arm64
    source-path: driver/
    kernel-src-url: "https://nv-tegra.nvidia.com/r/linux-nv-kernel.git"
    kernel-git-branch: "jetson_38.x"
    kernel-defconfig: "defconfig"
```

---

## 本地 CLI：`sys-verify`

从 [Releases](https://github.com/dongbai1395491616/sys-matrix-ci/releases) 下载对应平台静态二进制，或源码编译：

```bash
CGO_ENABLED=0 go build -ldflags "-s -w" -o sys-verify ./cmd/sys-verify

# 校验 Linux 内核模块 (.ko)
sys-verify inspect hello_kmod.ko \
  --kind kmod \
  --target centos7-x86_64 \
  --expect-arch x86_64 \
  --expect-vermagic "3.10.0-" \
  --require-gpl

# 校验微内核 / 自制 OS 裸机 ELF (ET_EXEC)
sys-verify inspect mini_microkernel.elf \
  --kind kernel-elf \
  --target baremetal-arm64 \
  --expect-arch arm64 \
  --expect-entry 0x4008 \
  --require-static \
  --qemu-status pass

# 汇总多平台目录 -> Markdown 矩阵表 + SHA256SUMS.txt
sys-verify summary --in dist --markdown-out dist/MATRIX_SUMMARY.md --sha256-out dist/SHA256SUMS.txt
```

### ELF 策略门禁码

| 类别 | 门禁码 | 校验项 |
| :--- | :--- | :--- |
| Linux `.ko` | `KMOD001` ~ `KMOD006` | `ET_REL` 重定位格式、`.gnu.linkonce.this_module`、`.modinfo` `vermagic`、目标架构、vermagic 前缀、GPL 许可防污染 |
| 裸机/微内核 ELF | `ELF001` ~ `ELF008` | `ET_EXEC`/`ET_DYN` 格式、`PT_LOAD` 可加载段、非零入口地址、目标架构、入口地址前缀、禁止 `PT_INTERP` 动态加载器、`.text` 代码段、QEMU 启动断言 |

---

## License

[MIT](LICENSE)
