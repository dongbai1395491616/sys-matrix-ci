#!/usr/bin/env bash
set -euo pipefail

ACTION_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="${1:?target profile required (e.g. centos7-x86_64, rocky9-x86_64, ubuntu2404-x86_64, rpi-arm64, jetson-thor-arm64)}"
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

echo "=== kmod-matrix-ci: building target '${TARGET_NAME}' in ${DOCKER_IMAGE} (host-isolated docker run) ==="
docker run --rm \
  -e HOST_UID="$(id -u)" \
  -e HOST_GID="$(id -g)" \
  -e TARGET_NAME="${TARGET_NAME}" \
  -e TARGET_ARCH="${TARGET_ARCH}" \
  -e BUILD_MODE="${BUILD_MODE}" \
  -e EOL_HEAL="${EOL_HEAL:-none}" \
  -e GITHUB_ACTIONS="${GITHUB_ACTIONS:-}" \
  -e DEFAULT_KERNEL_GIT_URL="${DEFAULT_KERNEL_GIT_URL:-}" \
  -e DEFAULT_KERNEL_TARBALL_URL="${DEFAULT_KERNEL_TARBALL_URL:-}" \
  -e DEFAULT_DEFCONFIG="${DEFAULT_DEFCONFIG:-}" \
  -e MODULE_PATH="${MODULE_PATH}" \
  -e OUTPUT_DIR="${OUTPUT_DIR}" \
  -e EXTRA_MAKE_ARGS="${EXTRA_MAKE_ARGS:-}" \
  -e EXTRA_FILES="${EXTRA_FILES:-}" \
  -e KERNEL_SRC_URL="${KERNEL_SRC_URL:-}" \
  -e KERNEL_GIT_BRANCH="${KERNEL_GIT_BRANCH:-}" \
  -e KERNEL_DEFCONFIG="${KERNEL_DEFCONFIG:-}" \
  -v "${WORKSPACE_DIR}:/src" \
  -v "${ACTION_ROOT}/scripts:/kmod-ci-scripts:ro" \
  -w /src \
  "${DOCKER_IMAGE}" \
  bash /kmod-ci-scripts/inside-container-build.sh

# Build kmod-verify Go binary if not already provided
VERIFY_BIN="${KMOD_VERIFY_BIN:-/tmp/kmod-verify}"
if [ ! -x "${VERIFY_BIN}" ]; then
  (cd "${ACTION_ROOT}" && CGO_ENABLED=0 go build -ldflags "-s -w" -o "${VERIFY_BIN}" ./cmd/kmod-verify)
fi

OUT_TARGET_DIR="${WORKSPACE_DIR}/${OUTPUT_DIR}/${TARGET_NAME}"
KVER="$(cat "${OUT_TARGET_DIR}/KVER.txt")"
VERMAGIC_EXPECT="${EXPECT_VERMAGIC_PREFIX:-${EXPECTED_VERMAGIC_PREFIX:-}}"

KO_LIST=()
while IFS= read -r ko; do
  KO_LIST+=("${ko}")
done < <(find "${OUT_TARGET_DIR}" -maxdepth 1 -name '*.ko' | sort)

for ko in "${KO_LIST[@]}"; do
  VERIFY_ARGS=(
    inspect "${ko}"
    --target "${TARGET_NAME}"
    --expect-arch "${TARGET_ARCH}"
    --json-out "${OUT_TARGET_DIR}/verify.json"
    --modinfo-out "${OUT_TARGET_DIR}/modinfo.txt"
  )
  if [ -n "${VERMAGIC_EXPECT}" ]; then
    VERIFY_ARGS+=(--expect-vermagic "${VERMAGIC_EXPECT}")
  fi
  if [ "${REQUIRE_GPL:-true}" = "true" ]; then
    VERIFY_ARGS+=(--require-gpl)
  fi
  "${VERIFY_BIN}" "${VERIFY_ARGS[@]}"
done

# Package compressed release archive + per-target SHA256SUMS
ARCHIVE_NAME="${ARTIFACT_PREFIX:-kmod}-${TARGET_NAME}-${KVER}.tar.gz"
(
  cd "${WORKSPACE_DIR}/${OUTPUT_DIR}"
  tar -czf "${ARCHIVE_NAME}" "${TARGET_NAME}"
  sha256sum "${ARCHIVE_NAME}" "${TARGET_NAME}"/*.ko > "${TARGET_NAME}/SHA256SUMS.txt"
)

echo "=== Verified & packaged: ${OUTPUT_DIR}/${ARCHIVE_NAME} ==="
