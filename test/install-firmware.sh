#!/bin/bash
# Exercise actual local ZIP staging, never a mounted Kobo.
set -euo pipefail
zip=${1:?pass a versioned firmware ZIP}
fw=${zip##*-firmware-}
fw=${fw%.zip}
case "$fw" in 5.18.270971|6.0.279225|6.1.286258) ;; *) exit 2 ;; esac
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
for shell in sh pwsh; do
  drive=$root/$shell
  mkdir -p "$drive/.kobo"
  if [[ $shell == sh ]]; then
    install=(sh scripts/install.sh "$drive" "$zip")
  else
    install=(pwsh -NoProfile -File scripts/install.ps1 -KoboDrive "$drive" -Package "$zip")
  fi
  printf 'test,,6.1.286259,\n' > "$drive/.kobo/version"
  if "${install[@]}"; then exit 1; fi
  test ! -e "$drive/.kobo/Kobo.tgz"
  printf 'test,,%s,\n' "$fw" > "$drive/.kobo/version"
  "${install[@]}"
  unzip -p "$zip" Kobo.tgz | cmp - "$drive/.kobo/Kobo.tgz"
  tar -tzf "$drive/.kobo/Kobo.tgz" | grep -Fx nickelite-optimize
  if [[ $fw == 5.18.270971 ]]; then
    test ! -e "$drive/.adds/nm/cloud-shortcuts.conf"
  else
    test -s "$drive/.adds/nm/cloud-shortcuts.conf"
  fi
  if "${install[@]}"; then exit 1; fi
  printf '%s: firmware, payload and pending-update checks passed\n' "$shell"
done
