import contextlib
import io
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from scripts.preflight import (
    main,
    validate_production_profile,
    PRODUCTION_PROFILE,
)


class PreflightFailureTests(unittest.TestCase):
    def run_preflight(self, genesis_dir):
        stdout = io.StringIO()
        stderr = io.StringIO()
        argv = [
            "preflight.py",
            "--chain-id", "inpinity-preflight-test-1",
            "--merkle-spec-id", "draft-merkle-v1",
            "--genesis-dir", str(genesis_dir),
        ]
        with patch.object(sys, "argv", argv):
            with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
                exit_code = main()
        return exit_code, stdout.getvalue(), stderr.getvalue()

    def test_missing_genesis_directory_returns_json_failure_and_nonzero(self):
        with tempfile.TemporaryDirectory() as temp:
            missing = Path(temp) / "missing-genesis"
            exit_code, stdout, stderr = self.run_preflight(missing)

        self.assertEqual(exit_code, 1)
        self.assertEqual(stdout, "")
        failure = json.loads(stderr)
        self.assertEqual(failure["status"], "FAIL")
        self.assertIn("manifest.json", failure["error"])

    def test_corrupt_manifest_returns_json_failure_and_nonzero(self):
        with tempfile.TemporaryDirectory() as temp:
            genesis = Path(temp) / "genesis"
            genesis.mkdir()
            (genesis / "manifest.json").write_text("{ invalid json", encoding="utf-8")
            exit_code, stdout, stderr = self.run_preflight(genesis)

        self.assertEqual(exit_code, 1)
        self.assertEqual(stdout, "")
        failure = json.loads(stderr)
        self.assertEqual(failure["status"], "FAIL")
        self.assertIn("manifest.json", failure["error"])


    def test_strict_manifest_errors_keep_filename(self):
        for raw in (b'{"N":1,"N":2}', b'{"N":NaN}', b'\xff', b' ' * 65537):
            with self.subTest(raw=raw[:32]), tempfile.TemporaryDirectory() as temp:
                genesis = Path(temp)
                (genesis / "manifest.json").write_bytes(raw)
                code, stdout, stderr = self.run_preflight(genesis)
                self.assertEqual((code, stdout), (1, ""))
                failure = json.loads(stderr)
                self.assertEqual(failure["status"], "FAIL")
                self.assertIn("manifest.json", failure["error"])


class ProductionProfileTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.genesis = Path(self.temp.name)
        (self.genesis / "manifest.json").write_text(
            json.dumps({"N": 1_000_000}),
            encoding="utf-8",
        )
        self.certificate = dict(PRODUCTION_PROFILE)

    def tearDown(self):
        self.temp.cleanup()

    def test_exact_production_profile_passes(self):
        validate_production_profile(self.certificate, self.genesis)

    def test_wrong_manifest_digit_count_fails(self):
        (self.genesis / "manifest.json").write_text(
            json.dumps({"N": 999_999}),
            encoding="utf-8",
        )
        with self.assertRaisesRegex(ValueError, "manifest N"):
            validate_production_profile(self.certificate, self.genesis)

    def test_wrong_certificate_values_fail(self):
        for field in PRODUCTION_PROFILE:
            with self.subTest(field=field):
                certificate = dict(self.certificate)
                certificate[field] -= 1
                with self.assertRaisesRegex(ValueError, field):
                    validate_production_profile(certificate, self.genesis)

    def test_boolean_is_not_accepted_as_integer(self):
        certificate = dict(self.certificate)
        certificate["slot_count"] = True
        with self.assertRaisesRegex(ValueError, "slot_count"):
            validate_production_profile(certificate, self.genesis)



if __name__ == "__main__":
    unittest.main()
