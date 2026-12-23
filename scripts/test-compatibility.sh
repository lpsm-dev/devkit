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
    grep -F -e "$flag" "$scratch/old-help" >/dev/null
    grep -F -e "$flag" "$scratch/new-help" >/dev/null
done
printf '# Project\n\n## Instalação\n\n## Usage\n' >"$scratch/old.md"
cp "$scratch/old.md" "$scratch/new.md"
"$scratch/gtoc" generate "$scratch/old.md" >/dev/null
"$scratch/devkit" docs toc generate "$scratch/new.md" >/dev/null
cmp "$scratch/old.md" "$scratch/new.md"
grep -F -e '#instalação' "$scratch/new.md" >/dev/null
if grep -F -e '[Project](#project)' "$scratch/new.md" >/dev/null; then
  printf '%s\n' "TOC still includes the document title H1" >&2
  exit 1
fi
grep -F -e '1\. [Instalação](#instalação)' "$scratch/new.md" >/dev/null
if grep -F -e 'back to top' "$scratch/new.md" >/dev/null; then
  printf '%s\n' "TOC still includes a back-to-top link" >&2
  exit 1
fi
"$scratch/devkit" gitlab clone --help >"$scratch/clone-help"
grep -F -e --instance-totals "$scratch/clone-help" >/dev/null
"$scratch/lint" --helper >/dev/null
"$scratch/gitlab-ci-lint" --version | grep -F -e 'GitLab CI Lint Version: 0.1.6' >/dev/null
status=0
"$scratch/gitlabrc" --version >"$scratch/version" || status=$?
test "$status" -eq 1
grep -F -e 'Version: 1.0.0' "$scratch/version" >/dev/null
printf '%s\n' 'Legacy and DevKit interfaces passed.'
