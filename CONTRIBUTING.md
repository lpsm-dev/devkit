# Contributing

Create a branch from `main`. Run `task hooks` to install the Git checks. Run `task check` before opening a pull request. When changing a CLI option, cover both entry points with the same fixture and document any deliberate behavior difference in the README.

The GitLab tests use local HTTP fixtures and temporary Git repositories. The compatibility script builds the binary in a temporary directory and tests its symlinks without editing your installed commands.
