#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
bash "${SCRIPT_DIR}/fix-eol-repos.sh" "${EOL_HEAL:-none}"

use_fast_ubuntu_mirror_in_gha() {
  if [ "${GITHUB_ACTIONS:-}" = "true" ]; then
    for f in /etc/apt/sources.list /etc/apt/sources.list.d/ubuntu.sources; do
      if [ -f "${f}" ]; then
        sed -i 's|http://archive.ubuntu.com/ubuntu|http://azure.archive.ubuntu.com/ubuntu|g' "${f}" || true
      fi
    done
  fi
}

prepare_native_yum() {
  yum install -y gcc make perl bc elfutils-libelf-devel kmod kernel-devel
  KVER="$(ls -1 /usr/src/kernels | sort -V | tail -n 1)"
  KDIR="/usr/src/kernels/${KVER}"
}

prepare_native_dnf() {
  dnf install -y gcc make perl bc elfutils-libelf-devel kmod kernel-devel
  KVER="$(ls -1 /usr/src/kernels | sort -V | tail -n 1)"
  KDIR="/usr/src/kernels/${KVER}"
}

prepare_native_apt_ubuntu() {
  export DEBIAN_FRONTEND=noninteractive
  use_fast_ubuntu_mirror_in_gha
  apt-get update -qq
  apt-get install -y --no-install-recommends gcc make perl bc libelf-dev kmod linux-headers-generic
  KDIR="$(ls -1d /usr/src/linux-headers-*-generic | sort -V | tail -n 1)"
  KVER="$(basename "${KDIR}" | sed 's/^linux-headers-//')"
}

prepare_native_apt_debian() {
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq
  apt-get install -y --no-install-recommends gcc make perl bc libelf-dev kmod linux-headers-amd64
  KDIR="$(ls -1d /usr/src/linux-headers-*-amd64 | sort -V | tail -n 1)"
  KVER="$(basename "${KDIR}" | sed 's/^linux-headers-//')"
}

prepare_arm64_cross_tools() {
  export DEBIAN_FRONTEND=noninteractive
  use_fast_ubuntu_mirror_in_gha
  apt-get update -qq
  apt-get install -y --no-install-recommends \
    build-essential bc bison flex libssl-dev libelf-dev perl gawk python3 \
    git ca-certificates curl bzip2 xz-utils zstd \
    gcc-aarch64-linux-gnu kmod
}

prepare_arm64_tree() {
  local work_kdir="/tmp/sys-ksrc"
  rm -rf "${work_kdir}"
  mkdir -p "${work_kdir}"

  if [ -n "${KERNEL_SRC_URL:-}" ]; then
    echo "[sys-ci] Fetching custom kernel tree: ${KERNEL_SRC_URL}"
    if [[ "${KERNEL_SRC_URL}" == *.git ]] || [[ "${KERNEL_SRC_URL}" == https://github.com/* && "${KERNEL_SRC_URL}" != *.tar* && "${KERNEL_SRC_URL}" != *.tbz2 ]]; then
      local branch_args=()
      if [ -n "${KERNEL_GIT_BRANCH:-}" ]; then
        branch_args=(--branch "${KERNEL_GIT_BRANCH}")
      fi
      git clone --depth=1 "${branch_args[@]}" "${KERNEL_SRC_URL}" "${work_kdir}"
    else
      curl -fsSL --retry 3 --retry-delay 2 "${KERNEL_SRC_URL}" -o /tmp/ksrc.archive
      tar -xf /tmp/ksrc.archive -C "${work_kdir}" --strip-components=1
      rm -f /tmp/ksrc.archive
    fi
  elif [ "${BUILD_MODE}" = "cross-arm64-git" ]; then
    echo "[sys-ci] Cloning ARM64 kernel source (${DEFAULT_KERNEL_GIT_URL}) ..."
    local branch_args=()
    if [ -n "${KERNEL_GIT_BRANCH:-}" ]; then
      branch_args=(--branch "${KERNEL_GIT_BRANCH}")
    fi
    git clone --depth=1 "${branch_args[@]}" "${DEFAULT_KERNEL_GIT_URL}" "${work_kdir}"
  elif [ "${BUILD_MODE}" = "cross-arm64-tarball" ]; then
    echo "[sys-ci] Downloading ARM64 kernel tarball (${DEFAULT_KERNEL_TARBALL_URL}) ..."
    curl -fsSL --retry 3 --retry-delay 2 "${DEFAULT_KERNEL_TARBALL_URL}" -o /tmp/ksrc.archive
    tar -xf /tmp/ksrc.archive -C "${work_kdir}" --strip-components=1
    rm -f /tmp/ksrc.archive
  else
    echo "[sys-ci] Installing distribution linux-source for ARM64 SBSA baseline ..."
    apt-get install -y --no-install-recommends linux-source
    local tarball
    tarball="$(find /usr/src -maxdepth 2 -name 'linux-source-*.tar.*' | sort -V | tail -n 1)"
    test -n "${tarball}"
    tar -xf "${tarball}" -C "${work_kdir}" --strip-components=1
  fi

  local defcfg="${KERNEL_DEFCONFIG:-${DEFAULT_DEFCONFIG:-defconfig}}"
  echo "[sys-ci] Preparing ARM64 kernel (${defcfg}) with CROSS_COMPILE=aarch64-linux-gnu- ..."
  make -C "${work_kdir}" ARCH=arm64 CROSS_COMPILE=aarch64-linux-gnu- "${defcfg}"
  if [ -x "${work_kdir}/scripts/config" ]; then
    "${work_kdir}/scripts/config" --file "${work_kdir}/.config" \
      --disable DEBUG_INFO_BTF \
      --disable MODULE_SIG \
      --disable MODULE_SIG_ALL || true
  fi
  make -C "${work_kdir}" ARCH=arm64 CROSS_COMPILE=aarch64-linux-gnu- olddefconfig
  make -C "${work_kdir}" -j"$(nproc)" ARCH=arm64 CROSS_COMPILE=aarch64-linux-gnu- modules_prepare

  KDIR="${work_kdir}"
  KVER="$(make -s -C "${KDIR}" ARCH=arm64 CROSS_COMPILE=aarch64-linux-gnu- kernelrelease)"
}

copy_extra_and_chown() {
  local out_dir="$1"
  if [ -n "${EXTRA_FILES:-}" ]; then
    for rel in ${EXTRA_FILES}; do
      if [ -f "/src/${rel}" ]; then
        cp -v "/src/${rel}" "${out_dir}/"
      fi
    done
  fi
  if [ -n "${HOST_UID:-}" ] && [ -n "${HOST_GID:-}" ]; then
    chown -R "${HOST_UID}:${HOST_GID}" "/src/${OUTPUT_DIR:-dist}"
  fi
}

build_baremetal_kernel() {
  export DEBIAN_FRONTEND=noninteractive
  use_fast_ubuntu_mirror_in_gha
  apt-get update -qq

  local pkgs=(make)
  if [ "${BUILD_MODE}" = "baremetal-arm64" ]; then
    pkgs+=(gcc-aarch64-linux-gnu binutils-aarch64-linux-gnu)
    if [ "${QEMU_BOOT_TEST:-false}" = "true" ]; then
      pkgs+=(qemu-system-arm)
    fi
  else
    pkgs+=(gcc-riscv64-linux-gnu binutils-riscv64-linux-gnu)
    if [ "${QEMU_BOOT_TEST:-false}" = "true" ]; then
      pkgs+=(qemu-system-misc)
    fi
  fi
  apt-get install -y --no-install-recommends "${pkgs[@]}"

  local src_abs="/src/${MODULE_PATH:-.}"
  local build_copy="/tmp/sysbuild"
  rm -rf "${build_copy}"
  cp -a "${src_abs}" "${build_copy}"

  local cross="${CROSS_PREFIX:-aarch64-linux-gnu-}"
  make -C "${build_copy}" ARCH="${TARGET_ARCH}" CROSS_COMPILE="${cross}" clean >/dev/null 2>&1 || true
  if [ -n "${EXTRA_MAKE_ARGS:-}" ]; then
    # shellcheck disable=SC2086
    make -C "${build_copy}" -j"$(nproc)" ARCH="${TARGET_ARCH}" CROSS_COMPILE="${cross}" ${EXTRA_MAKE_ARGS}
  else
    make -C "${build_copy}" -j"$(nproc)" ARCH="${TARGET_ARCH}" CROSS_COMPILE="${cross}"
  fi

  local out_dir="/src/${OUTPUT_DIR:-dist}/${TARGET_NAME}"
  rm -rf "${out_dir}"
  mkdir -p "${out_dir}"

  mapfile -t ELF_FILES < <(find "${build_copy}" -maxdepth 3 -name '*.elf' | sort)
  if [ "${#ELF_FILES[@]}" -eq 0 ]; then
    echo "[sys-ci] ERROR: No .elf kernel binary produced in ${build_copy}" >&2
    exit 1
  fi
  for ef in "${ELF_FILES[@]}"; do
    cp -v "${ef}" "${out_dir}/"
  done
  while IFS= read -r bf; do
    cp -v "${bf}" "${out_dir}/"
  done < <(find "${build_copy}" -maxdepth 3 -name '*.bin' | sort)

  echo "elf64" > "${out_dir}/KVER.txt"

  if [ "${QEMU_BOOT_TEST:-false}" = "true" ]; then
    local elf_target="${out_dir}/$(basename "${ELF_FILES[0]}")"
    local qemu_args=(-machine "${QEMU_MACHINE:-virt}" -nic none -display none -serial stdio -monitor none -kernel "${elf_target}")
    if [ -n "${QEMU_CPU:-}" ]; then
      qemu_args+=(-cpu "${QEMU_CPU}")
    fi
    echo "[sys-ci] Running QEMU boot smoke test: ${QEMU_BIN} ${qemu_args[*]}"
    set +e
    timeout "${QEMU_TIMEOUT:-15}s" "${QEMU_BIN}" "${qemu_args[@]}" > "${out_dir}/qemu-boot.log" 2>&1
    local qrc=$?
    set -e
    echo "=== QEMU UART Boot Log (exit=${qrc}) ==="
    cat "${out_dir}/qemu-boot.log"
    echo "========================================="

    if [ -n "${QEMU_EXPECT:-}" ]; then
      if grep -Fq "${QEMU_EXPECT}" "${out_dir}/qemu-boot.log"; then
        echo "pass" > "${out_dir}/QEMU_STATUS.txt"
      else
        echo "[sys-ci] ERROR: Expected string '${QEMU_EXPECT}' not found in QEMU boot log" >&2
        echo "fail" > "${out_dir}/QEMU_STATUS.txt"
      fi
    elif [ "${qrc}" -eq 0 ] || [ -s "${out_dir}/qemu-boot.log" ]; then
      echo "pass" > "${out_dir}/QEMU_STATUS.txt"
    else
      echo "fail" > "${out_dir}/QEMU_STATUS.txt"
    fi
  else
    echo "skipped" > "${out_dir}/QEMU_STATUS.txt"
  fi

  copy_extra_and_chown "${out_dir}"
  echo "[sys-ci] Built ${#ELF_FILES[@]} freestanding ELF image(s) into ${out_dir}"
}

case "${BUILD_MODE}" in
  baremetal-arm64|baremetal-riscv64)
    build_baremetal_kernel
    exit 0
    ;;
  native-yum) prepare_native_yum ;;
  native-dnf) prepare_native_dnf ;;
  native-apt-ubuntu) prepare_native_apt_ubuntu ;;
  native-apt-debian) prepare_native_apt_debian ;;
  cross-arm64-git|cross-arm64-tarball|cross-arm64-ubuntu-source)
    prepare_arm64_cross_tools
    prepare_arm64_tree
    ;;
  *)
    echo "Unsupported BUILD_MODE: ${BUILD_MODE}" >&2
    exit 1
    ;;
esac

echo "[sys-ci] Target=${TARGET_NAME} Arch=${TARGET_ARCH} KVER=${KVER} KDIR=${KDIR}"

MOD_ABS="/src/${MODULE_PATH:-.}"
BUILD_COPY="/tmp/modbuild"
rm -rf "${BUILD_COPY}"
cp -a "${MOD_ABS}" "${BUILD_COPY}"

MAKE_ENV=(ARCH="${TARGET_ARCH}" KDIR="${KDIR}" KSRC="${KDIR}" KVER="${KVER}")
if [ "${TARGET_ARCH}" = "arm64" ]; then
  export KBUILD_MODPOST_WARN=1
  MAKE_ENV+=(CROSS_COMPILE=aarch64-linux-gnu- KBUILD_MODPOST_WARN=1)
fi

if [ -f "${BUILD_COPY}/Makefile" ] && grep -qE '^modules[[:space:]]*:' "${BUILD_COPY}/Makefile"; then
  make -C "${BUILD_COPY}" "${MAKE_ENV[@]}" clean >/dev/null 2>&1 || true
  if [ -n "${EXTRA_MAKE_ARGS:-}" ]; then
    # shellcheck disable=SC2086
    make -C "${BUILD_COPY}" -j"$(nproc)" "${MAKE_ENV[@]}" ${EXTRA_MAKE_ARGS} modules
  else
    make -C "${BUILD_COPY}" -j"$(nproc)" "${MAKE_ENV[@]}" modules
  fi
else
  if [ -n "${EXTRA_MAKE_ARGS:-}" ]; then
    # shellcheck disable=SC2086
    make -C "${KDIR}" M="${BUILD_COPY}" -j"$(nproc)" "${MAKE_ENV[@]}" ${EXTRA_MAKE_ARGS} modules
  else
    make -C "${KDIR}" M="${BUILD_COPY}" -j"$(nproc)" "${MAKE_ENV[@]}" modules
  fi
fi

OUT_DIR="/src/${OUTPUT_DIR:-dist}/${TARGET_NAME}"
rm -rf "${OUT_DIR}"
mkdir -p "${OUT_DIR}"

mapfile -t KO_FILES < <(find "${BUILD_COPY}" -maxdepth 3 -name '*.ko' | sort)
if [ "${#KO_FILES[@]}" -eq 0 ]; then
  echo "[sys-ci] ERROR: No .ko files produced in ${BUILD_COPY}" >&2
  exit 1
fi

for ko in "${KO_FILES[@]}"; do
  cp -v "${ko}" "${OUT_DIR}/"
done
echo "${KVER}" > "${OUT_DIR}/KVER.txt"

copy_extra_and_chown "${OUT_DIR}"
echo "[sys-ci] Built ${#KO_FILES[@]} kernel module(s) into ${OUT_DIR}"
