#!/bin/sh
# Download the pinned gws and gh binaries used by the Workspace and GitHub mocks.
# Usage: scripts/fetch-mock-clis.sh [dest-dir]
set -eu
dest="${1:-$HOME/.local/bin}"
mkdir -p "$dest"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

gws_url="https://github.com/googleworkspace/cli/releases/download/v0.22.5/google-workspace-cli-x86_64-unknown-linux-musl.tar.gz"
gws_sha="4db473dde4b1ab872e4ff35d769b0d4af1f1a6441a605e79d5cf8ada9c87e920"
gh_url="https://github.com/cli/cli/releases/download/v2.103.0/gh_2.103.0_linux_amd64.tar.gz"
gh_sha="fdd768eb70f6409f80fcfa9f3a1c0adf0fc98d827ab3ce0bed2ac22762c5d786"

fetch() {
  url="$1"
  sha="$2"
  out="$3"
  curl -fsSL "$url" -o "$out"
  echo "$sha  $out" | sha256sum -c -
}

fetch "$gws_url" "$gws_sha" "$tmp/gws.tgz"
tar -xzf "$tmp/gws.tgz" -C "$tmp"
install -m 0755 "$tmp/gws" "$dest/gws"

fetch "$gh_url" "$gh_sha" "$tmp/gh.tgz"
tar -xzf "$tmp/gh.tgz" -C "$tmp"
install -m 0755 "$tmp/gh_2.103.0_linux_amd64/bin/gh" "$dest/gh"

echo "installed $dest/gws ($("$dest/gws" --version)) and $dest/gh"
"$dest/gh" version | head -n 1
