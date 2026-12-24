<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# DevKit

DevKit combines image maintenance, GitLab repositories, Markdown documentation and GitLab CI in one Go binary with Cobra.

[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[1. Install and use](#1-install-and-use)<br>
[2. Credentials and execution](#2-credentials-and-execution)<br>
[3. Code and verification](#3-code-and-verification)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. Install and use

Run the script to build `devkit` and create links for the old command names in `~/.local/bin`. To test in another directory, pass the destination as an argument.

```sh
sh scripts/install-local.sh
```

| Old command | DevKit command |
|---|---|
| `drprune gh images --untagged --dry-run` | `devkit registry prune gh images --untagged --dry-run` |
| `gitlabrc --namespace equipe --tree` | `devkit gitlab clone --namespace equipe --tree` |
| `gtoc generate README.md --dry-run` | `devkit docs toc generate README.md --dry-run` |
| `lint --values values.yml` | `devkit gitlab ci lint --values values.yml` |
| `gitlab-ci-lint --file .gitlab-ci.yml --endpoint URL` | `devkit gitlab ci lint --file .gitlab-ci.yml --endpoint URL` |

Use `--help` on any command. On Windows, a copy of the executable with the old name and the `.exe` extension enables the same interface.

## 2. Credentials and execution

- **Registry.** Use `GH_TOKEN`, `GH_USERNAME` and `GH_CONTAINER`. Check candidates with `--dry-run` before a removal. The `gh insights` and `gl insights` commands remain available. `gl images` still shows the pending-operation message from the original.
- **GitLab.** Use `GITLAB_TOKEN` with `GITLAB_URL` to list and clone. `GITLAB_CLONE_METHOD` chooses HTTPS or SSH, and Git uses its own credential mechanism for clone and fetch. The `gitlabrc` alias prefers `main` and `master`, as in the original. `devkit gitlab clone` uses the project default branch. `--tree`, `--dry-run` and `--instance-totals` query the API without cloning.
- **CI.** Use `GITLAB_TOKEN` with `GITLAB_ENDPOINT` or `GITLAB_URL`. Pass `--project` with the base URL, or pass the full lint endpoint. The command sends the YAML to the indicated instance. Use `--values` or `VALUES` to select a configuration file. If it finds an implicit `values.yml`, the legacy command asks for an explicit selection. That prevents a project file from choosing the token destination or the YAML to send. The legacy interface keeps a successful exit for an invalid lint result, while `devkit gitlab ci lint` returns failure in that case.
- **Documentation.** `generate` and `analyze` keep the actions and options of `gtoc`. `generate` omits a single leading H1, the document title, so the table of contents starts at the first section. When a heading already carries its outline number, the entry keeps that number and does not add another. `analyze` formats a root README as title, description, CI labels, summary and sections, with one back-to-top link at the end. `check` fails when that anatomy is missing. `gtoc upgrade` looks for a DevKit release. The upgrade installer requires the published checksum before replacing the binary.

## 3. Code and verification

The main command builds the Cobra tree from the registry, Markdown and GitLab packages. The executable name selects the old interface. The shared GitLab HTTP client does not follow redirects and does not send credentials to the Git subprocess.

To install the hooks and understand the delivery gate, see [the contribution guide](CONTRIBUTING.md). Check [the source licenses](licenses/) before redistributing. Use `task check` to validate the build, `go vet`, the race suite and the old-name tests. After installing a new version, run `sh scripts/test-compatibility.sh` on the installed revision and compare the TOC preview and a test GitLab group tree with the previous version. On a regression, return to the previous binary or the archived checkout.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
