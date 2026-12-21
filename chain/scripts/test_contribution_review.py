import copy
import json
from pathlib import Path
import subprocess
import sys
import unittest

import contribution_review as c


DEMO = Path(__file__).parent / "testdata/contributions_v1.json"


class ContributionTest(unittest.TestCase):
    def setUp(self):
        self.doc = json.loads(DEMO.read_text())
        self.events = self.doc["events"]

    def reject(self, index, **changes):
        doc = copy.deepcopy(self.doc)
        doc["events"][index].update(changes)
        with self.assertRaises(ValueError):
            c.replay(doc)

    def test_domain_receipts(self):
        before = copy.deepcopy(self.doc)
        r = c.replay(self.doc)
        self.assertEqual(self.doc, before)
        self.assertEqual(r, c.replay(before))
        self.assertEqual(set(c.DOMAINS), {s for p in r["profiles"].values() for s in p})
        self.assertEqual(r["profiles"]["dev"]["code"], {"accepted": 1, "fresh": 0, "milestones": 1})
        self.assertEqual(len({x["receipt"] for x in r["records"].values()}), 6)
        self.assertEqual(len(r["history"]), len(self.events))
        self.assertEqual(r["history"][-1]["head"], r["head"])

    def test_appeal_and_correction(self):
        r = c.replay(self.doc)
        self.assertEqual(r["records"]["guide"]["reviewers"], ["anna", "ben"])
        self.assertEqual(r["records"]["guide"]["state"], "accepted")
        self.reject(5, actor="outsider")
        self.reject(6, actor="anna")
        self.reject(4, decision="accept")
        self.doc["events"] = self.events[:7]
        self.events[6]["decision"] = "reject"
        r = c.replay(self.doc)
        self.assertEqual(r["records"]["guide"]["state"], "upheld")
        self.assertEqual(r["profiles"]["dev"]["documentation"]["accepted"], 0)

    def test_milestones_and_budget(self):
        self.assertEqual(c.replay(self.doc)["simulated"], {"approved": 80, "reserved": 0, "unassigned": 20})
        self.reject(2, stage=2)
        self.reject(2, stage=True)
        self.reject(2, actor="anna")
        self.reject(7, id="feature")
        self.reject(3, deliverable="unrelated")
        self.doc["policy"]["budget"] = 79
        with self.assertRaisesRegex(ValueError, "overcommitted"):
            c.replay(self.doc)

    def test_separation_of_duties(self):
        self.doc["policy"]["reviewers"].append("dev")
        self.events[1]["actor"] = "dev"
        with self.assertRaisesRegex(ValueError, "independent"):
            c.replay(self.doc)
        self.events[1]["actor"] = "anna"
        self.doc["policy"]["reviewers"].remove("dev")
        self.doc["policy"]["approvers"].append("dev")
        self.reject(2, actor="dev")
        self.doc["policy"]["approvers"].append("anna")
        with self.assertRaisesRegex(ValueError, "overlapping"):
            c.replay(self.doc)

    def test_one_receipt_one_stage(self):
        stages = self.doc["policy"]["bounties"]["release"]
        stages[1] = stages[0].copy()
        self.events[7]["id"] = "feature"
        with self.assertRaisesRegex(ValueError, "ineligible receipt"):
            c.replay(self.doc)

    def test_pinned_demo_and_detached_report(self):
        report = c.replay(self.doc)
        self.assertEqual(report["report_sha256"], "fc308abda757f52fd9b225e2c54b2bceb1b1c174e26d5465849995bd76b5f3e7")
        report["rules"]["fresh_days"] = 1
        report["records"]["guide"]["entry"]["actor"] = "other"
        self.assertEqual(self.events[3]["actor"], "dev")
        self.assertEqual(c.RULES["fresh_days"], 90)

    def test_no_consensus_or_payment_outputs(self):
        r = c.replay(self.doc)
        self.assertEqual(set(r), {"rules", "policy", "as_of", "history", "head",
                                  "records", "profiles", "simulated", "report_sha256"})
        for domains in r["profiles"].values():
            for metrics in domains.values():
                self.assertEqual(set(metrics), {"fresh", "accepted", "milestones"})
        self.assertEqual(sum(r["simulated"].values()), self.doc["policy"]["budget"])

    def test_freshness_boundary(self):
        self.doc["as_of"] = 90
        a = c.replay(self.doc)
        self.doc["as_of"] = 91
        b = c.replay(self.doc)
        self.assertTrue(a["records"]["feature"]["fresh"])
        self.assertFalse(b["records"]["feature"]["fresh"])
        self.assertEqual(a["head"], b["head"])
        self.assertNotEqual(a["report_sha256"], b["report_sha256"])
        self.assertEqual(a["simulated"], b["simulated"])

    def test_signals_are_advisory(self):
        self.events[-2]["evidence"] = self.events[-6]["evidence"]
        self.events[-1]["decision"] = "reject"
        r = c.replay(self.doc)
        mod = r["records"]["triage"]
        self.assertEqual(mod["signals"], ["shared_evidence", "shared_source"])
        self.assertEqual(mod["state"], "accepted")
        self.events[-1]["decision"] = "accept"
        with self.assertRaisesRegex(ValueError, "duplicate evidence"):
            c.replay(self.doc)

    def test_repeated_reviewer(self):
        self.events[-2]["actor"] = "ops"
        r = c.replay(self.doc)
        self.assertIn("repeated_reviewer", r["records"]["relay"]["signals"])
        self.assertEqual(r["profiles"]["ops"]["relayer"]["accepted"], 1)

    def test_duplicate_commit(self):
        self.events[-2].update(domain="code", source="github:fork/project@"+"a"*40)
        with self.assertRaisesRegex(ValueError, "duplicate commit"):
            c.replay(self.doc)

    def test_closed_schema_and_consensus_boundary(self):
        for key in ("stake", "voting_power", "validator", "mint", "payout"):
            self.reject(0, **{key: 1})
        self.reject(0, domain="staking")
        self.reject(0, source="github:example/demo@abc")
        self.reject(0, evidence="z"*64)
        self.reject(1, day=0)
        self.reject(1, day=101)
        self.reject(1, day=True)
        self.reject(3, id="feature")
        self.reject(0, actor="<script>")
        self.doc["policy"]["version"] = "future"
        with self.assertRaises(ValueError):
            c.replay(self.doc)
        with self.assertRaises(ValueError):
            json.loads('{"a":1,"a":2}', object_pairs_hook=c.unique)

    def test_report_and_html(self):
        r = c.replay(self.doc)
        cmd = [sys.executable, "-B", c.__file__, str(DEMO), "--html", "--expect-report"]
        view = subprocess.check_output(cmd+[r["report_sha256"]], text=True)
        for word in ("triage", "verified_link", r["report_sha256"], "inpinity.contributions.v1"):
            self.assertIn(word, view)
        self.events[1]["reason"] = "changed"
        other = c.replay(self.doc)
        self.assertNotEqual(r["head"], other["head"])
        bad = subprocess.run(cmd+[other["report_sha256"]], capture_output=True)
        self.assertNotEqual(bad.returncode, 0)
        self.assertEqual(bad.stdout, b"")


if __name__ == "__main__":
    unittest.main()
