#!/usr/bin/env python3
"""Check an actual GHCR dry-run with the workflow's read-only token."""

import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys


ANSI = re.compile(r"\x1b\[[0-9;]*m")


class ProofError(Exception):
    """A verification failure safe to show in GitHub Actions."""


def command(args, explanation):
    result = subprocess.run(
        args, stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=70
    )
    if result.returncode:
        # Do not emit the subprocess environment or raw HTTP diagnostics.
        raise ProofError(f"{explanation} (exit {result.returncode})")
    return result.stdout + "\n" + result.stderr


def version_metadata(pages):
    versions = {}
    for page in pages:
        for version in page:
            key = version["id"]
            tags = version["metadata"]["container"]["tags"]
            if key in versions or type(key) is not int:
                raise ProofError("GHCR versions contain duplicate or invalid IDs")
            if not isinstance(tags, list) or any(not isinstance(tag, str) for tag in tags):
                raise ProofError("GHCR returned invalid container tags")
            versions[key] = tuple(sorted(tags))
    if not versions or not any("fixture-v1" in tags for tags in versions.values()):
        raise ProofError("The expected fixture tag is missing from GHCR")
    return versions


def list_versions(owner, name):
    endpoint = f"users/{owner}/packages/container/{name}/versions"
    output = command(
        ["gh", "api", "--method", "GET", "--paginate", "--slurp", endpoint, "-f", "per_page=100"],
        "Cannot list versions of the fixture with the workflow token",
    )
    return version_metadata(json.loads(output))


def preview_evidence(output):
    count, candidates = None, set()
    for line in output.splitlines():
        if not line.startswith("{"):
            continue
        log = json.loads(line)
        if log["level"] in {"error", "fatal", "panic"}:
            raise ProofError("DevKit logged an error during the dry-run")
        text = ANSI.sub("", log["msg"])
        if match := re.fullmatch(r"✅ We have (\d+) versions in this package", text):
            count = int(match[1])
        if match := re.fullmatch(r"✅ (\d+)", text):
            candidates.add(int(match[1]))
    if count is None:
        raise ProofError("DevKit did not report a version count")
    return count, candidates


def verify(binary, owner, name):
    before = list_versions(owner, name)
    output = command(
        [str(binary), "registry", "prune", "gh", "images",
         "--name", owner, "--container", name, "--dry-run", "--untagged",
         "--log-format", "json", "--log-output", "stdout", "--log-level", "info"],
        "DevKit failed to run the dry-run",
    )
    count, candidates = preview_evidence(output)
    if before != list_versions(owner, name):
        raise ProofError("The fixture's version IDs or tags changed during validation")
    expected = {key for key, tags in before.items() if not tags}
    if count != len(before) or candidates != expected:
        raise ProofError("DevKit's count or candidate IDs do not match the GHCR API")
    return count, len(candidates)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    args = parser.parse_args()
    owner = os.environ["GITHUB_REPOSITORY_OWNER"].lower()
    name = os.environ["FIXTURE_NAME"]
    if owner != "lpsm-dev" or not re.fullmatch(r"devkit-ghcr-smoke-\d+", name):
        raise ProofError("This proof is scoped to the DevKit fixture")
    count, candidates = verify(args.binary, owner, name)
    result = (
        "GHCR dry-run verified.\n\n"
        "| Evidence | Result |\n|---|---|\n"
        f"| Versions read from GHCR | {count} |\n"
        f"| Untagged candidates | {candidates} |\n"
        "| Version IDs and tags before/after | Identical |\n"
    )
    print(result)
    if summary := os.environ.get("GITHUB_STEP_SUMMARY"):
        with Path(summary).open("a", encoding="utf-8") as handle:
            handle.write(result)


if __name__ == "__main__":
    try:
        main()
    except ProofError as error:
        sys.exit(str(error))
    except (KeyError, OSError, subprocess.TimeoutExpired, TypeError, ValueError):
        sys.exit("GHCR proof could not complete or parse the expected data")
