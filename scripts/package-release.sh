#!/bin/sh
set -eu
version=$(sed -n 's/^VERSION := //p' Makefile)
root=$(pwd)
[ -n "$version" ] && [ -f Kobo.tgz ] && [ -f src/libnm.so ] || { echo 'Build the Qt 6 package first.' >&2; exit 1; }
mkdir -p "dist/$version"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
sh scripts/build-optimizer.sh "$tmp/helper"
mkdir "$tmp/helper/imageformats"
cp src/libnm.so "$tmp/helper/imageformats/libnm.so"
tar -xOzf Kobo.tgz imageformats/libnm.so | cmp - src/libnm.so
tar -C "$tmp/helper" --owner=root --group=root --mode=755 -czf "$tmp/Kobo.tgz" imageformats/libnm.so nickelite-optimize
for firmware in 5.18.270971 6.0.279225 6.1.286258; do
  mkdir -p "$tmp/$firmware"
  cp "$tmp/Kobo.tgz" "$tmp/helper/optimizer-licenses.txt" "$tmp/$firmware/"
  if [ "$firmware" = 6.0.279225 ] || [ "$firmware" = 6.1.286258 ]; then
    cp dist/firmware-6.0.279225/cloud-shortcuts.conf "$tmp/$firmware/cloud-shortcuts.conf"
  fi
  (cd "$tmp/$firmware" && sha256sum * > SHA256SUMS)
  name="Nickelite-$version-firmware-$firmware.zip"
  (cd "$tmp/$firmware" && zip -q "$tmp/$name" ./*)
  mv "$tmp/$name" "$root/dist/$version/$name"
done
(cd dist/kfmon && sha256sum -c SHA256SUMS)
cp dist/kfmon/*.zip "dist/$version/"
(cd "dist/$version" && sha256sum *.zip > SHA256SUMS)
