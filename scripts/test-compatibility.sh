#!/bin/sh
set -eu
workspace=$(CDPATH='' cd -- "$(dirname "$0")/.." && pwd -P)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
cd "$workspace"
go build -o "$scratch/devkit" ./cmd/devkit
for name in drprune gtoc gitlabrc lint gitlab-ci-lint; do
    ln -s devkit "$scratch/$name"
    "$scratch/$name" --help >/dev/null
done
"$scratch/devkit" registry prune gh images --help >"$scratch/new-help"
"$scratch/drprune" gh images --help >"$scratch/old-help"
for flag in --dry-run --untagged --older-than --token --container; do
    rg --fixed-strings -- "$flag" "$scratch/old-help" >/dev/null
    rg --fixed-strings -- "$flag" "$scratch/new-help" >/dev/null
done
printf '# Project\n\n## Instalação\n\n## Usage\n' >"$scratch/old.md"
cp "$scratch/old.md" "$scratch/new.md"
"$scratch/gtoc" generate "$scratch/old.md" >/dev/null
"$scratch/devkit" docs toc generate "$scratch/new.md" >/dev/null
cmp "$scratch/old.md" "$scratch/new.md"
rg --fixed-strings '#instalação' "$scratch/new.md" >/dev/null
"$scratch/devkit" gitlab clone --help >"$scratch/clone-help"
rg --fixed-strings -- --instance-totals "$scratch/clone-help" >/dev/null
"$scratch/lint" --helper >/dev/null
"$scratch/gitlab-ci-lint" --version | rg --fixed-strings 'GitLab CI Lint Version: 0.1.6' >/dev/null
status=0
"$scratch/gitlabrc" --version >"$scratch/version" || status=$?
test "$status" -eq 1
rg --fixed-strings 'Version: 1.0.0' "$scratch/version" >/dev/null
printf '%s\n' 'Legacy and DevKit interfaces passed.'
