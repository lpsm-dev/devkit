#!/bin/sh
set -eu
project=$(CDPATH='' cd -- "$(dirname "$0")/.." && pwd -P)
destination=${1:-"$HOME/.local/bin"}
mkdir -p "$destination"
destination=$(CDPATH='' cd -- "$destination" && pwd -P)
for name in drprune gtoc gitlabrc lint gitlab-ci-lint; do
    path="$destination/$name"
    if [ -e "$path" ] || [ -L "$path" ]; then
        if [ ! -L "$path" ] || [ "$(readlink "$path")" != devkit ]; then
            printf 'Refusing to replace %s\n' "$path" >&2
            exit 1
        fi
    fi
done
if [ -e "$destination/devkit" ] || [ -L "$destination/devkit" ]; then
    if [ -L "$destination/devkit" ] || [ ! -f "$destination/devkit" ] ||
        ! go version -m "$destination/devkit" 2>/dev/null |
            awk '$1 == "path" && $2 == "github.com/lpsm-dev/devkit/cmd/devkit" { own = 1 } END { exit !own }'; then
        printf 'Refusing to replace %s\n' "$destination/devkit" >&2
        exit 1
    fi
fi
staged=$(mktemp "$destination/.devkit.XXXXXXXX")
trap 'rm -f "$staged"' EXIT HUP INT TERM
cd "$project"
go build -trimpath -o "$staged" ./cmd/devkit
mv -f "$staged" "$destination/devkit"
for name in drprune gtoc gitlabrc lint gitlab-ci-lint; do
    if [ ! -L "$destination/$name" ]; then ln -s devkit "$destination/$name"; fi
done
"$destination/devkit" --version
