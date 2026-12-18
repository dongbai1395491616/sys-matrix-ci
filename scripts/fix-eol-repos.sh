#!/usr/bin/env bash
set -euo pipefail

MODE="${1:-none}"
case "${MODE}" in
  centos7)
    echo "[eol-heal] Switching CentOS 7 repositories to https://vault.centos.org ..."
    sed -i \
      -e 's|^mirrorlist=|#mirrorlist=|g' \
      -e 's|^#baseurl=http://mirror.centos.org|baseurl=https://vault.centos.org|g' \
      -e 's|^baseurl=http://mirror.centos.org|baseurl=https://vault.centos.org|g' \
      /etc/yum.repos.d/CentOS-*.repo
    yum clean all
    ;;
  debian)
    echo "[eol-heal] Ensuring Debian EOL/oldstable apt repositories remain reachable ..."
    if ! apt-get update -qq; then
      echo "[eol-heal] Falling back to archive.debian.org ..."
      sed -i \
        -e 's|http://deb.debian.org/debian|http://archive.debian.org/debian|g' \
        -e 's|http://security.debian.org/debian-security|http://archive.debian.org/debian-security|g' \
        /etc/apt/sources.list
      echo 'Acquire::Check-Valid-Until "false";' > /etc/apt/apt.conf.d/99no-check-valid-until
      apt-get update -qq
    fi
    ;;
  none|"")
    ;;
  *)
    echo "[eol-heal] Unknown mode: ${MODE}" >&2
    exit 1
    ;;
esac
