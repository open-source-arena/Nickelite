#!/bin/sh
# Build outside the Qt SDK. The static helper runs independently of Nickel's
# C library and SQLite; include notices for all code linked into the helper.
set -eu
out=${1:?absolute output directory required}
case "$out" in /*) ;; *) exit 1 ;; esac
mkdir -p "$out"
cd optimizer
export GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=1
export CC="zig cc -target arm-linux-musleabihf -mcpu=cortex_a7"
go build -mod=readonly -trimpath -tags sqlite_omit_load_extension \
  -ldflags '-s -w -linkmode external -extldflags -static' -o "$out/nickelite-optimize" .
llvm-strip --strip-unneeded "$out/nickelite-optimize"
modules=$(go list -mod=readonly -deps -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Dir}}{{end}}{{end}}' .)
zig_dir=$(dirname "$(realpath "$(command -v zig)")")
musl=${ZIG_LIB_DIR:-$zig_dir/../lib/zig}/libc/musl/COPYRIGHT
{
  printf 'musl\n'
  cat "$musl"
  printf '%s\n' "$(go env GOROOT)" "$modules" | sort -u | while IFS= read -r dir; do
    [ -n "$dir" ] || continue
    printf '\n%s\n' "$(basename "$dir")"
    cat "$dir/LICENSE"
  done
} > "$out/optimizer-licenses.txt"
