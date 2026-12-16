#!/bin/bash
# The Qt-only archive must not accidentally be shipped as the optimizer build.
set -euo pipefail
release=${1:?pass the versioned release directory}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
for fw in 5.18.270971 6.0.279225 6.1.286258; do
  unzip -q "$release"/Nickelite-*-firmware-"$fw".zip -d "$work/$fw"
  (
    cd "$work/$fw"
    sha256sum -c SHA256SUMS
    tar -xzf Kobo.tgz
    test -s imageformats/libnm.so
    test -x nickelite-optimize
    test -s optimizer-licenses.txt
    file nickelite-optimize | grep -E 'ELF 32-bit .*ARM.*statically linked'
  )
done
