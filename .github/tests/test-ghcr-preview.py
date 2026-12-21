"""Test the GHCR evidence checks without making live requests."""

import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch


SCRIPT = Path(__file__).resolve().parents[2] / "scripts/verify-ghcr-preview.py"
SPEC = importlib.util.spec_from_file_location("ghcr_preview", SCRIPT)
proof = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(proof)


class GHCRPreviewTests(unittest.TestCase):
    def test_validation_requires_dry_run_and_matches_untagged_ids(self):
        versions = {42: ("fixture-v1",), 43: ()}
        output = ('BANNER\n{"level":"info","msg":"✅ We have 2 versions in this package"}\n'
                  '{"level":"info","msg":"✅ 43"}\n')
        with patch.object(proof, "list_versions", side_effect=[versions, versions]):
            with patch.object(proof, "command", return_value=output) as run:
                self.assertEqual(proof.verify(Path("/fake/devkit"), "lpsm-dev", "fixture"), (2, 1))
                args = run.call_args.args[0]
                self.assertIn("--dry-run", args)
                self.assertIn("--untagged", args)
                self.assertNotIn("--token", args)

    def test_changed_tag_fails_verification(self):
        with patch.object(proof, "list_versions", side_effect=[{42: ("fixture-v1",)}, {42: ()}]):
            with patch.object(proof, "command", return_value='{"level":"info","msg":"✅ We have 1 versions in this package"}'):
                with self.assertRaisesRegex(proof.ProofError, "changed during validation"):
                    proof.verify(Path("/fake/devkit"), "lpsm-dev", "fixture")

    def test_rejects_zero_exit_with_api_error_log(self):
        with self.assertRaisesRegex(proof.ProofError, "logged an error"):
            proof.preview_evidence('{"level":"error","msg":"example error"}')

    def test_requires_a_nonempty_fixture_with_the_expected_tag(self):
        with self.assertRaisesRegex(proof.ProofError, "fixture tag"):
            proof.version_metadata([[]])


if __name__ == "__main__":
    unittest.main()
