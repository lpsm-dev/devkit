#!/bin/sh
set -eu

# Git hooks can inherit repository-local variables. The tests spawn Git in
# fixture repositories, so those variables must not redirect Git back here.
git_variables=$(git rev-parse --local-env-vars)
# shellcheck disable=SC2086 # Git prints one variable name per line.
unset $git_variables
exec task check
