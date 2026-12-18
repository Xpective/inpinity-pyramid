"""AIC-053 synthetic constitutional review tests."""
import copy
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import watchdog
from pyramid_language import commitment


class WatchdogTests(unittest.TestCase):
    def setUp(self):
        self.refs = watchdog.reference()
        self.scenario = watchdog.example(self.refs)

    def report(self):
        return watchdog.assess(self.scenario, self.refs)

    def set_weight(self, domain, ai, human, unknown=0):
        self.scenario["control"][domain] = {
            "total": ai + human + unknown, "ai": ai, "human": human, "unknown": unknown}

    def codes(self):
        return {f["code"] for f in self.report()["findings"]}

    def test_reference_only(self):
        report = watchdog.run()
        self.assertEqual(report["decision"], "no_scenario_submitted")
        self.assertEqual(report["reference"], self.refs)
        self.assertFalse(report["approved"])

    def test_exact_project_boundary(self):
        for domain in ("citizen", "economic", "council"):
            self.set_weight(domain, 37, 63)
        r = self.report()
        self.assertEqual(r["violation_count"], 0)
        self.assertEqual(r["decision"], "review_required")
        self.assertFalse(r["approved"])

    def test_project_over_cap(self):
        self.set_weight("economic", 38, 62)
        self.assertEqual(self.report()["violation_count"], 2)

    def test_unknown_not_human(self):
        self.set_weight("citizen", 37, 62, 1)
        self.assertIn("unclassified_control", self.codes())
        self.assertIn("human_control_below_minimum", self.codes())
        self.assertIn("ai_control_bound_exceeded", self.codes())

    def test_exact_one_third_bft_fails(self):
        self.set_weight("consensus", 1, 2)
        self.scenario["consensus_cap_bps"] = 3333
        self.assertFalse(self.report()["control_checks"]["consensus"]["ai_bound_met"])
        self.assertFalse(self.report()["control_checks"]["consensus"]["human_bound_met"])

    def test_bft_37_forbidden(self):
        self.set_weight("consensus", 37, 63)
        self.scenario["consensus_cap_bps"] = 3700
        self.assertIn("unsafe_proposed_consensus_cap", self.codes())

    def test_proposed_cap_is_not_approval(self):
        self.set_weight("consensus", 10, 90)
        self.scenario["consensus_cap_bps"] = 1000
        self.assertEqual(self.report()["violation_count"], 0)
        self.assertIn("consensus_cap_not_approved_by_this_review", self.codes())
        self.scenario["consensus_cap_bps"] = 999
        self.assertIn("proposed_consensus_cap_exceeded", self.codes())

    def test_unspecified_cap(self):
        self.scenario["consensus_cap_bps"] = None
        self.assertIn("consensus_cap_not_specified", self.codes())
        self.assertFalse(self.report()["approved"])

    def test_human_only_rights(self):
        self.scenario["ai_rights_vote_weight"] = 1
        self.scenario["forbidden"]["ai_self_authorization"] = True
        self.assertIn("ai_vote_on_ai_rights", self.codes())
        self.assertIn("ai_self_authorization", self.codes())

    def test_genesis_reference_and_flags(self):
        self.scenario["reference"]["genesis_manifest_sha256"] = "0"*64
        self.scenario["forbidden"]["genesis_change"] = True
        self.assertIn("reference_mismatch", self.codes())
        self.assertIn("genesis_change", self.codes())

    def test_every_forbidden_and_required_flag(self):
        for key in watchdog.FORBIDDEN:
            self.scenario["forbidden"][key] = True
        for key in watchdog.REQUIRED:
            self.scenario["required"][key] = False
        r = self.report()
        self.assertEqual(r["violation_count"], len(watchdog.FORBIDDEN) + len(watchdog.REQUIRED))
        self.assertEqual({f["article"] for f in r["findings"]},
                         {"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"})

    def test_supply_draft_separate(self):
        self.scenario["supply_policy_change"] = True
        self.assertIn("supply_policy_change_requires_separate_review", self.codes())
        self.assertFalse(self.report()["approved"])

    def test_invalid_inputs(self):
        original = copy.deepcopy(self.scenario)
        for key, value in (("total", 0), ("ai", True), ("human", -1),
                           ("unknown", 1), ("total", watchdog.MAX_WEIGHT+1)):
            self.scenario = copy.deepcopy(original)
            self.scenario["control"]["citizen"][key] = value
            with self.assertRaises(ValueError):
                self.report()
        self.scenario = copy.deepcopy(original)
        self.scenario["required"].pop("appeal_available")
        with self.assertRaises(ValueError):
            self.report()

    def test_stability_and_no_authority(self):
        before = copy.deepcopy(self.scenario)
        r = self.report()
        self.assertEqual(r, self.report())
        self.assertEqual(before, self.scenario)
        self.assertFalse(r["executed"])
        self.assertFalse(r["activated"])
        self.assertFalse(r["approved"])
        self.assertEqual(r["authorization"], "none")
        digest = r.pop("report_sha256")
        self.assertEqual(digest, commitment(r))

    def test_read_only_file_and_bounded_json(self):
        with tempfile.TemporaryDirectory() as work:
            p = Path(work) / "scenario.json"
            p.write_text(json.dumps(self.scenario), encoding="utf-8")
            before = p.read_bytes()
            self.assertEqual(watchdog.run(p), self.report())
            self.assertEqual(p.read_bytes(), before)
            p.write_text('{"schema":1,"schema":2}', encoding="utf-8")
            with self.assertRaises(ValueError):
                watchdog.run(p)

    def test_cli_demo_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            output = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "watchdog", "--demo"]), redirect_stdout(output):
                ai_core.main()
            r = json.loads(output.getvalue())
            self.assertEqual(r, watchdog.demo())
            self.assertEqual(r["violation_count"], 6)
            self.assertEqual(r["decision"], "violations_detected")
            self.assertFalse(r["approved"])
            self.assertEqual(list(Path(work).iterdir()), [])
