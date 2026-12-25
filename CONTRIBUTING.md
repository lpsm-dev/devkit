# Contributing

## 1. Set up the checkout

Install Go, Task, Lefthook, Gitleaks, Python 3, actionlint and yamllint. Run `task hooks` once in the checkout. The Go lint task uses golangci-lint at the pinned version. When that binary is absent, the lint script installs the official release for Linux or Darwin after checking its SHA-256, and falls back to building it with Go on other platforms.

| Command | What it checks |
|---|---|
| `task staged` | Index consistency, whitespace and secret scanning |
| `task lint` | Go formatting, vet, complexity and GitHub Actions syntax |
| `task test` | Go race tests and offline legacy command compatibility |
| `task check` | Python checks, module download, then lint and race tests together |
| `task gate:changed` | Committed diff from `origin/main` and the full delivery checks |

## 2. Deliver a change

Branch from `main`. Use Conventional Commit subjects. Lefthook checks the message at commit time and checks all outgoing commits before pushing. Push the branch and open a pull request. The `check / task check` job runs the shared GitHub workflow. Pushes to `main` run lint and race tests as separate jobs.

When changing a CLI option, cover both entry points with the same fixture and document any deliberate behavior difference in the README. The tests use local HTTP fixtures and temporary Git repositories. For a different PR base, run `task gate:changed -- --base REF`.

## 3. Verify the setup

Run `task hooks` after updating the checkout. Run `task gate:changed` locally and confirm `check / task check` passes on the pull request. If the checkout is registered with the Harness, run `"${AGENTS_HOME:-$HOME/.agents}/hooks/stop-gate.sh" verify` and keep the tree ID with the delivery evidence.

## 4. Validate GHCR in Actions

After merging, open the **GHCR smoke test** workflow and dispatch it on `main`. Its preparation job publishes a scratch image to a dedicated fixture package only if the package is absent. The separate verification job uses the repository token with package read access. It compares the DevKit `--dry-run --untagged` candidates with the GitHub API and checks that version IDs and tags are identical before and after. Read the workflow summary for the result. Re-running the workflow reuses the synthetic fixture.
