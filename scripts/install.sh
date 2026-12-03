#!/bin/sh
# Installs the Quindim helper on Linux from a GitHub release, after checking its SHA-256.
set -eu

base="${PROOFREADER_RELEASE_URL:-https://github.com/Gabrielmarlier3/quindim/releases/latest/download}"

case "$(uname -s)" in
  Linux) ;;
  *) echo "quindim: this installer is for Linux; on Windows, download quindim-windows-amd64.exe from the release page" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) echo "quindim: there is no build for $(uname -m)" >&2; exit 1 ;;
esac
for tool in curl tar sha256sum; do
  command -v "$tool" >/dev/null 2>&1 || { echo "quindim: $tool is required" >&2; exit 1; }
done

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
asset="quindim-linux-$arch.tar.gz"
curl -fsSL -o "$work/$asset" "$base/$asset"
curl -fsSL -o "$work/SHA256SUMS" "$base/SHA256SUMS"
if ! (cd "$work" && grep "  $asset\$" SHA256SUMS | sha256sum -c --quiet -); then
  echo "quindim: $asset does not match SHA256SUMS; nothing was installed" >&2
  exit 1
fi
tar -xzf "$work/$asset" -C "$work"
"$work/quindim-linux-$arch/quindim" install "$@"
