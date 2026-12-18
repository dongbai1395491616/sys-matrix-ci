#!/usr/bin/env bash
set -euo pipefail

ACTION_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="${1:?target profile required (e.g. centos7-x86_64, rocky9-x86_64, ubuntu2404-x86_64, rpi-arm64, jetson-thor-arm64, baremetal-arm64)}"
PROFILE_FILE="${ACTION_ROOT}/profiles/${TARGET}.env"
if [ ! -f "${PROFILE_FILE}" ]; then
  echo "Unknown target profile: ${TARGET}" >&2
  ls -1 "${ACTION_ROOT}/profiles/" >&2
  exit 1
fi

# shellcheck disable=SC1090
source "${PROFILE_FILE}"

WORKSPACE_DIR="${WORKSPACE_DIR:-$(pwd)}"
OUTPUT_DIR="${OUTPUT_DIR:-dist}"
MODULE_PATH="${MODULE_PATH:-.}"
EFFECTIVE_KIND="${ARTIFACT_KIND_OVERRIDE:-${ARTIFACT_KIND:-kmod}}"

echo "=== sys-matrix-ci: building target '${TARGET_NAME}' (${EFFECTIVE_KIND}) in ${DOCKER_IMAGE} (host-isolated docker run) ==="
docker run --rm \
  -e HOST_UID="$(id -u)" \
  -e HOST_GID="$(id -g)" \
  -e TARGET_NAME="${TARGET_NAME}" \
  -e TARGET_ARCH="${TARGET_ARCH}" \
  -e ARTIFACT_KIND="${EFFECTIVE_KIND}" \
  -e BUILD_MODE="${BUILD_MODE}" \
  -e EOL_HEAL="${EOL_HEAL:-none}" \
  -e GITHUB_ACTIONS="${GITHUB_ACTIONS:-}" \
  -e DEFAULT_KERNEL_GIT_URL="${DEFAULT_KERNEL_GIT_URL:-}" \
  -e DEFAULT_KERNEL_TARBALL_URL="${DEFAULT_KERNEL_TARBALL_URL:-}" \
  -e DEFAULT_DEFCONFIG="${DEFAULT_DEFCONFIG:-}" \
  -e CROSS_PREFIX="${CROSS_PREFIX:-}" \
  -e QEMU_BIN="${QEMU_BIN:-}" \
  -e QEMU_MACHINE="${QEMU_MACHINE:-virt}" \
  -e QEMU_CPU="${QEMU_CPU:-}" \
  -e QEMU_BOOT_TEST="${QEMU_BOOT_TEST:-false}" \
  -e QEMU_EXPECT="${QEMU_EXPECT:-}" \
  -e QEMU_TIMEOUT="${QEMU_TIMEOUT:-15}" \
  -e MODULE_PATH="${MODULE_PATH}" \
  -e OUTPUT_DIR="${OUTPUT_DIR}" \
  -e EXTRA_MAKE_ARGS="${EXTRA_MAKE_ARGS:-}" \
  -e EXTRA_FILES="${EXTRA_FILES:-}" \
  -e KERNEL_SRC_URL="${KERNEL_SRC_URL:-}" \
  -e KERNEL_GIT_BRANCH="${KERNEL_GIT_BRANCH:-}" \
  -e KERNEL_DEFCONFIG="${KERNEL_DEFCONFIG:-}" \
  -v "${WORKSPACE_DIR}:/src" \
  -v "${ACTION_ROOT}/scripts:/sys-ci-scripts:ro" \
  -w /src \
  "${DOCKER_IMAGE}" \
  bash /sys-ci-scripts/inside-container-build.sh

# Build sys-verify Go binary if not already provided
VERIFY_BIN="${SYS_VERIFY_BIN:-/tmp/sys-verify}"
if [ ! -x "${VERIFY_BIN}" ]; then
  (cd "${ACTION_ROOT}" && CGO_ENABLED=0 go build -ldflags "-s -w" -o "${VERIFY_BIN}" ./cmd/sys-verify)
fi

OUT_TARGET_DIR="${WORKSPACE_DIR}/${OUTPUT_DIR}/${TARGET_NAME}"
KVER="$(cat "${OUT_TARGET_DIR}/KVER.txt")"

if [ "${EFFECTIVE_KIND}" = "kernel-elf" ]; then
  ENTRY_EXPECT="${EXPECT_ENTRY_PREFIX:-${EXPECTED_ENTRY_PREFIX:-}}"
  QEMU_STATUS="$(cat "${OUT_TARGET_DIR}/QEMU_STATUS.txt" 2>/dev/null || echo skipped)"
  ELF_LIST=()
  while IFS= read -r ef; do
    ELF_LIST+=("${ef}")
  done < <(find "${OUT_TARGET_DIR}" -maxdepth 1 -name '*.elf' | sort)

  for ef in "${ELF_LIST[@]}"; do
    JSON_OUT="${OUT_TARGET_DIR}/verify.json"
    INFO_OUT="${OUT_TARGET_DIR}/elfinfo.txt"
    if [ "${#ELF_LIST[@]}" -gt 1 ]; then
      STEM="$(basename "${ef}" .elf)"
      JSON_OUT="${OUT_TARGET_DIR}/${STEM}.verify.json"
      INFO_OUT="${OUT_TARGET_DIR}/${STEM}.elfinfo.txt"
    fi
    VERIFY_ARGS=(
      inspect "${ef}"
      --kind kernel-elf
      --target "${TARGET_NAME}"
      --expect-arch "${TARGET_ARCH}"
      --qemu-status "${QEMU_STATUS}"
      --json-out "${JSON_OUT}"
      --info-out "${INFO_OUT}"
    )
    if [ -n "${ENTRY_EXPECT}" ]; then
      VERIFY_ARGS+=(--expect-entry "${ENTRY_EXPECT}")
    fi
    if [ "${REQUIRE_STATIC:-true}" = "false" ]; then
      VERIFY_ARGS+=(--require-static=false)
    fi
    "${VERIFY_BIN}" "${VERIFY_ARGS[@]}"
  done
else
  VERMAGIC_EXPECT="${EXPECT_VERMAGIC_PREFIX:-${EXPECTED_VERMAGIC_PREFIX:-}}"
  KO_LIST=()
  while IFS= read -r ko; do
    KO_LIST+=("${ko}")
  done < <(find "${OUT_TARGET_DIR}" -maxdepth 1 -name '*.ko' | sort)

  for ko in "${KO_LIST[@]}"; do
    JSON_OUT="${OUT_TARGET_DIR}/verify.json"
    INFO_OUT="${OUT_TARGET_DIR}/modinfo.txt"
    if [ "${#KO_LIST[@]}" -gt 1 ]; then
      STEM="$(basename "${ko}" .ko)"
      JSON_OUT="${OUT_TARGET_DIR}/${STEM}.verify.json"
      INFO_OUT="${OUT_TARGET_DIR}/${STEM}.modinfo.txt"
    fi
    VERIFY_ARGS=(
      inspect "${ko}"
      --kind kmod
      --target "${TARGET_NAME}"
      --expect-arch "${TARGET_ARCH}"
      --json-out "${JSON_OUT}"
      --info-out "${INFO_OUT}"
    )
    if [ -n "${VERMAGIC_EXPECT}" ]; then
      VERIFY_ARGS+=(--expect-vermagic "${VERMAGIC_EXPECT}")
    fi
    if [ "${REQUIRE_GPL:-true}" = "true" ]; then
      VERIFY_ARGS+=(--require-gpl)
    fi
    "${VERIFY_BIN}" "${VERIFY_ARGS[@]}"
  done
fi

ARCHIVE_NAME="${ARTIFACT_PREFIX:-sys}-${TARGET_NAME}-${KVER}.tar.gz"
(
  cd "${WORKSPACE_DIR}/${OUTPUT_DIR}"
  tar -czf "${ARCHIVE_NAME}" "${TARGET_NAME}"
  sha256sum "${ARCHIVE_NAME}" > "${TARGET_NAME}/SHA256SUMS.txt"
  find "${TARGET_NAME}" -maxdepth 1 \( -name '*.ko' -o -name '*.elf' -o -name '*.bin' \) | sort | xargs -r sha256sum >> "${TARGET_NAME}/SHA256SUMS.txt"
)

echo "=== Verified & packaged: ${OUTPUT_DIR}/${ARCHIVE_NAME} ==="
