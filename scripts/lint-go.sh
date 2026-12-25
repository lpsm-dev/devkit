#!/bin/sh
set -eu

# Prefer a matching binary. When it is absent, install the official release
# instead of compiling golangci-lint through the module proxy on every CI run.
version=v2.16.0
ver=${version#v}

if command -v golangci-lint >/dev/null 2>&1 &&
    golangci-lint version | grep -F "has version ${ver} " >/dev/null; then
    exec golangci-lint run
fi

os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
case "$arch" in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) arch= ;;
esac

sha=
case "$os-$arch" in
    linux-amd64) sha=9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758 ;;
    linux-arm64) sha=528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066 ;;
    darwin-amd64) sha=7710ab59de86192b35ec8426689c2f872a76ee4bd9bb32d1b5250a46bcdbe073 ;;
    darwin-arm64) sha=8f3104e0d219eab74e020263cc3b7a19f5b8868bbf4778ccce2eaaa86bfe5bcf ;;
esac

if [ -n "$sha" ] && command -v curl >/dev/null 2>&1; then
    cache_root=${XDG_CACHE_HOME:-"${HOME:-/tmp}/.cache"}/devkit
    bindir="$cache_root/golangci-lint-$ver-$os-$arch"
    binary="$bindir/golangci-lint"
    if [ ! -x "$binary" ] ||
        ! "$binary" version | grep -F "has version ${ver} " >/dev/null; then
        tmp=$(mktemp -d)
        trap 'rm -rf "$tmp"' EXIT HUP INT TERM
        archive="golangci-lint-${ver}-${os}-${arch}.tar.gz"
        url="https://github.com/golangci/golangci-lint/releases/download/${version}/${archive}"
        curl --proto '=https' --proto-redir '=https' -fsSL --retry 3 "$url" -o "$tmp/$archive"
        if command -v sha256sum >/dev/null 2>&1; then
            printf '%s  %s\n' "$sha" "$tmp/$archive" | sha256sum --check -
        else
            printf '%s  %s\n' "$sha" "$tmp/$archive" | shasum -a 256 --check -
        fi
        mkdir -p "$bindir"
        tar -xOzf "$tmp/$archive" "golangci-lint-${ver}-${os}-${arch}/golangci-lint" >"$binary"
        chmod 755 "$binary"
        rm -rf "$tmp"
        trap - EXIT HUP INT TERM
    fi
    exec "$binary" run
fi

exec go run "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$version" run
