#!/usr/bin/env bash
#
# Runs CPUeater without installing anything: downloads the right version for
# this machine, checks the file, runs it and cleans up.
#
#   ./run.sh                              scan the whole machine
#   ./run.sh bench                        any CPUeater command works
#   CPUEATER_VERSION=v0.1.1 ./run.sh      use a fixed version
set -euo pipefail

repo=https://github.com/jouhariya/CPUeater

fail() {
  echo "run.sh: $1" >&2
  exit 1
}

# download <address> <file>: use curl or wget, whichever is there
download() {
  if command -v curl >/dev/null; then
    curl -fsSL -o "$2" "$1"
  elif command -v wget >/dev/null; then
    wget -qO "$2" "$1"
  else
    fail "this needs curl or wget"
  fi
}

main() {
  [ "$(uname -s)" = Linux ] || fail "CPUeater only works on Linux"
  case "$(uname -m)" in
    x86_64) file=CPUeater-linux-amd64 ;;
    aarch64 | arm64) file=CPUeater-linux-arm64 ;;
    *) fail "no download for $(uname -m), try: go install github.com/jouhariya/CPUeater@latest" ;;
  esac

  if [ -n "${CPUEATER_VERSION:-}" ]; then
    from=$repo/releases/download/$CPUEATER_VERSION
  else
    from=$repo/releases/latest/download
  fi

  folder=$(mktemp -d)
  trap 'rm -rf "$folder"' EXIT

  download "$from/$file" "$folder/$file" || fail "could not download $from/$file"
  download "$from/checksums.txt" "$folder/checksums.txt" || fail "could not download the checksums"
  (cd "$folder" && grep " $file\$" checksums.txt | sha256sum --check --quiet) || fail "the download is damaged, try again"

  chmod +x "$folder/$file"
  "$folder/$file" "$@"
}

# Everything is inside main, so a download of this script that breaks off
# halfway does nothing instead of running half of it.
main "$@"