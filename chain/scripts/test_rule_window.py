import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import rule_window as rules
import test_restart_evidence as fixtures


class RulesTest(unittest.TestCase):
    def setUp(self):
        self.node = fixtures.RestartTest()
        self.node.setUp()
        self.addCleanup(self.node.doCleanups)
        self.fault = None

    def rpc(self, method, **kwargs):
        height = kwargs.get("height", 0)
        limits = {"max_bytes": "22020096", "max_gas": "-1"}
        if method == "consensus_params":
            if self.fault == "limit":
                limits["max_gas"] = "0"
            if self.fault == "switch":
                self.node.node = "b" * 40
            return {"block_height": str(height + int(self.fault == "height")),
                    "consensus_params": {"block": limits, "validator": {"pub_key_types": ["ed25519"]},
                                         "version": {"app": "0"},
                                         "evidence": {"max_bytes": "200" if self.fault == "other"
                                                      and height >= 75 else "100"}}}
        data = self.node.rpc(method, **kwargs)
        if method in ("block", "commit"):
            header = data["block" if method == "block" else "signed_header"]["header"]
            header["consensus_hash"] = rules.consensus_hash(limits).upper()
            if self.fault == "upgrade" and height >= 100:
                header["version"]["app"] = "1"
        return data

    def run_window(self):
        return rules.observe(self.rpc, self.node.path, start=50)

    def test_repeat_and_absent_app(self):
        self.node.fault = "omitted_app"
        report = self.run_window()
        self.assertEqual(report, self.run_window())
        self.assertEqual(report["count"], 100)
        self.assertEqual(len(report["segments"]), 1)
        segment = report["segments"][0]
        self.assertEqual((segment["first"], segment["last"], segment["app_version"]), (50, 149, 0))

    def test_unhashed_parameter_drift(self):
        old = self.run_window()
        self.fault = "other"
        new = self.run_window()
        a, b = new["segments"]
        self.assertEqual((a["last"], b["first"]), (74, 75))
        self.assertEqual(a["consensus_hash"], b["consensus_hash"])
        self.assertNotEqual(a["parameters_sha256"], b["parameters_sha256"])
        self.assertNotEqual(old["timeline_sha256"], new["timeline_sha256"])

    def test_version_boundary(self):
        self.fault = "upgrade"
        a, b = self.run_window()["segments"]
        self.assertEqual((a["app_version"], b["app_version"], b["first"]), (0, 1, 100))

    def test_reject_inconsistent_inputs(self):
        for fault, message in (("limit", "hash mismatch"), ("height", "parameter height"),
                               ("switch", "identity changed")):
            with self.subTest(fault=fault), self.assertRaisesRegex(ValueError, message):
                self.fault = fault
                self.run_window()

    def test_bad_limit(self):
        for value in (True, None, "-2", "01", 2**63):
            with self.assertRaises(ValueError):
                rules.consensus_hash({"max_bytes": value, "max_gas": 0})

    def test_manifest_and_leaf_drift(self):
        with tempfile.TemporaryDirectory() as folder:
            p = Path(folder) / "manifest.json"
            p.write_text('{"schema_version":true}')
            with self.assertRaisesRegex(ValueError, "manifest version"):
                rules.local_reference(p)
            p.write_text('{"schema_version":1}')
            with self.assertRaisesRegex(ValueError, "manifest drift"):
                rules.local_reference(p)
            data = json.loads(rules.FIXTURE.read_bytes())
            data["leaves"][1]["sha256"] = "0"*64
            p.write_text(json.dumps(data))
            with patch.object(rules, "FIXTURE", p), self.assertRaisesRegex(ValueError, "leaf encoding"):
                rules.local_reference()
