# DevKit

DevKit ships one Go binary using Cobra. Read the README for the public command and compatibility contracts.

- The entry point is `cmd/devkit`. Keep Markdown, registry and GitLab behavior in their own packages under `internal`.
- Preserve the legacy command names, short flags, environment variables and documented exit behavior. Add an offline compatibility fixture before changing a command contract.
- Use GitLab or registry API fixtures for tests. Never use real credentials or delete real registry content in tests.
- Run `task check` and the pre-push checks. Use Conventional Commits and open subsequent changes against `main`.
