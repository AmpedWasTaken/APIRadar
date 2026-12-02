#!/usr/bin/env bash
set -euo pipefail

os="$1"
arch="$2"
ts_root="$3"
node_version="v24.23.0"
case "$arch" in
  amd64) node_arch=x64 ;;
  arm64) node_arch=arm64 ;;
  *) exit 1 ;;
esac
case "$os" in
  windows) platform=win; extension=zip ;;
  linux|darwin) platform="$os"; extension=tar.xz ;;
  *) exit 1 ;;
esac
name="node-$node_version-$platform-$node_arch"
archive="$name.$extension"
url="https://nodejs.org/dist/$node_version"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
curl --fail --silent --show-error --location "$url/$archive" -o "$work/$archive"
curl --fail --silent --show-error --location "$url/SHASUMS256.txt" -o "$work/SHASUMS256.txt"
(cd "$work"; awk -v file="$archive" '$2 == file { print }' SHASUMS256.txt | sha256sum -c -)
if [ "$os" = windows ]; then
  unzip -q "$work/$archive" -d "$work"
  node="$work/$name/node.exe"
else
  tar -xJf "$work/$archive" -C "$work"
  node="$work/$name/bin/node"
fi
mkdir -p internal/source/runtime
gzip -n -c "$node" > internal/source/runtime/node.gz
gzip -n -c "$ts_root/lib/typescript.js" > internal/source/runtime/typescript.js.gz
cp "$work/$name/LICENSE" internal/source/runtime/NODE-LICENSE
cp "$ts_root/LICENSE.txt" internal/source/runtime/TYPESCRIPT-LICENSE
cp "$ts_root/ThirdPartyNoticeText.txt" internal/source/runtime/TYPESCRIPT-NOTICES
