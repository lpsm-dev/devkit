"""Keep GitHub Actions workflows pinned and on the shared PR check."""

from pathlib import Path
import re
import unittest


ROOT = Path(__file__).resolve().parents[2]
WORKFLOWS = ROOT / ".github/workflows"
SHA_USE = re.compile(r"uses:\s+\S+@([0-9a-f]{40})\b")
USES = re.compile(r"uses:\s+(\S+)")
TASK_CHECK_PIN = (
    "lpsm-dev/lpsm-dev/.github/workflows/task-check.yaml@"
    "a648f72612beca63205b7c042e81f08b6b7b5385"
)


class WorkflowSecurityTests(unittest.TestCase):
    def workflows(self):
        files = sorted(WORKFLOWS.glob("*.yaml"))
        self.assertTrue(files)
        return files

    def test_third_party_actions_are_pinned_to_a_commit(self):
        for path in self.workflows():
            text = path.read_text()
            for match in USES.finditer(text):
                spec = match.group(1)
                if spec.startswith("./"):
                    continue
                self.assertRegex(
                    spec,
                    r"@[0-9a-f]{40}$",
                    f"{path.name} must pin {spec} to a full commit SHA",
                )
                self.assertIsNotNone(SHA_USE.search(f"uses: {spec}"))

    def test_workflows_start_with_empty_permissions(self):
        for path in self.workflows():
            text = path.read_text()
            self.assertRegex(
                text,
                r"(?m)^permissions:\s*\{\}\s*$",
                f"{path.name} must start from permissions: {{}}",
            )

    def test_checkouts_do_not_persist_credentials(self):
        for path in self.workflows():
            text = path.read_text()
            if "actions/checkout@" not in text:
                continue
            self.assertIn("persist-credentials: false", text, path.name)
            self.assertNotIn("persist-credentials: true", text, path.name)

    def test_jobs_set_a_timeout(self):
        for path in self.workflows():
            text = path.read_text()
            jobs = text.split("\njobs:\n", 1)[1]
            job_blocks = re.split(r"\n  [A-Za-z0-9_-]+:\n", "\n" + jobs)
            named_jobs = [
                block for block in job_blocks if "runs-on:" in block or "uses:" in block
            ]
            self.assertTrue(named_jobs, path.name)
            for block in named_jobs:
                if re.search(r"(?m)^    uses:", block):
                    continue
                self.assertIn("timeout-minutes:", block, path.name)

    def test_workflows_do_not_interpolate_github_event_into_run(self):
        for path in self.workflows():
            text = path.read_text()
            self.assertNotIn("pull_request_target", text, path.name)
            for match in re.finditer(r"(?m)^(\s+)run: \|?\n((?:\1  .*\n)+)", text):
                self.assertNotIn("${{ github.event", match.group(2), path.name)
            for match in re.finditer(r"(?m)^\s+run: (.+)$", text):
                self.assertNotIn("${{ github.event", match.group(1), path.name)

    def test_pull_requests_keep_the_shared_task_check_pin(self):
        text = (WORKFLOWS / "_task-check.yaml").read_text()
        self.assertIn(TASK_CHECK_PIN, text)
        self.assertIn("profile: go", text)
        self.assertNotIn("golangci-lint", text)

    def test_main_ci_keeps_race_compatibility_and_gofmt(self):
        text = (WORKFLOWS / "ci.yaml").read_text()
        self.assertIn("go test -race ./...", text)
        self.assertIn("./scripts/test-compatibility.sh", text)
        self.assertIn('test -z "$(gofmt -l cmd internal)"', text)
        self.assertIn("cache: true", text)


if __name__ == "__main__":
    unittest.main()
