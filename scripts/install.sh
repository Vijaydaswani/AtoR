#!/usr/bin/env sh
set -eu

# Source installer: works from a checkout and is safe to rerun. Release
# downloads are enabled by setting ATOR_RELEASE_URL to a .tar.gz asset URL.
prefix="${PREFIX:-$HOME/.local}"
mkdir -p "$prefix/bin"
go_bin="${GO:-go}"
if [ -x ".tools/go/bin/go" ]; then go_bin=".tools/go/bin/go"; fi

if [ -f "go.mod" ] && command -v "$go_bin" >/dev/null 2>&1; then
  "$go_bin" build -o "$prefix/bin/ator" ./cmd/ator
elif [ -n "${ATOR_RELEASE_URL:-}" ]; then
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT INT TERM
  curl --fail --silent --show-error --location "$ATOR_RELEASE_URL" -o "$tmp/ator.tgz"
  tar -xzf "$tmp/ator.tgz" -C "$tmp"
  binary="$(find "$tmp" -type f -name ator -perm -u+x | head -n 1)"
  [ -n "$binary" ] || { echo "release archive does not contain ator" >&2; exit 1; }
  install -m 0755 "$binary" "$prefix/bin/ator"
else
  echo "Run this script from an AToR checkout, or set ATOR_RELEASE_URL to a release archive." >&2
  exit 1
fi

echo "Installed ator to $prefix/bin/ator"
case ":${PATH}:" in *":$prefix/bin:"*) ;; *) echo "Add $prefix/bin to PATH to use ator." ;; esac
echo "Run 'ator service install' to keep the root runtime in the background on supported platforms."
