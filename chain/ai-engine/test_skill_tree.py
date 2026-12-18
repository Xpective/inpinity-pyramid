"""Synthetic AIC-047 regressions; no skill certification."""
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import examiner, learning_core, skill_tree
from pyramid_language import commitment


def repin(report):
    report["report_sha256"] = commitment({k: v for k, v in report.items() if k != "report_sha256"})


class SkillTreeTests(unittest.TestCase):
    def setUp(self):
        self.core, _, _, _ = examiner.fixtures()
        result = examiner.demo()
        self.p, self.g = result["preflight"], result["grade"]

    def build(self):
        return skill_tree.build(self.core, self.p, self.p["report_sha256"],
                                self.g, self.g["report_sha256"])

    def test_catalog(self):
        r = skill_tree.build(self.core)
        self.assertEqual(r["counts"], {"tracks": 7, "nodes": 21, "language_scopes": 33,
                                       "scopes_with_evidence": 0, "verified_skills": 0,
                                       "unlocked_skills": 0})
        seen = set()
        for row in r["nodes"]:
            self.assertNotIn(row["id"], seen)
            self.assertTrue(set(row["prerequisites"]) <= seen)
            seen.add(row["id"])

    def test_empty(self):
        r = skill_tree.build(learning_core.Core())
        self.assertEqual(r["decision"], "awaiting_competence_evidence")
        self.assertIsNone(r["evidence"])
        self.assertTrue(all(s["status"] == "awaiting_exam" for s in r["language_scopes"]))

    def test_exact_scope_mapping(self):
        r = self.build()
        scopes = {(s["language"], s["task"]): s for s in r["language_scopes"]}
        self.assertEqual(r["counts"]["scopes_with_evidence"], 2)
        self.assertEqual(scopes["de", "sense"]["counts"]["correct_answer"], 1)
        self.assertEqual(scopes["en", "sense"]["counts"]["correct_abstention"], 1)
        self.assertEqual(scopes["de", "pos"]["status"], "awaiting_exam")
        self.assertIsNone(scopes["he", "sense"]["counts"])
        self.assertTrue(r["evidence"]["matches_current_checkpoint"])

    def test_no_unlock_even_perfect_scores(self):
        for row in self.g["by_scope"]:
            n = sum(row["counts"].values())
            row["counts"] = dict.fromkeys(row["counts"], 0)
            row["counts"]["correct_answer"] = n
        self.g["counts"] = dict.fromkeys(self.g["counts"], 0)
        self.g["counts"]["correct_answer"] = self.g["total"]
        repin(self.g)
        r = self.build()
        self.assertEqual(r["counts"]["verified_skills"], 0)
        self.assertTrue(all(not n["verified"] and not n["unlocked"] for n in r["nodes"]))

    def test_different_checkpoint(self):
        self.core = learning_core.Core()
        r = self.build()
        self.assertFalse(r["evidence"]["matches_current_checkpoint"])
        self.assertEqual({s["status"] for s in r["language_scopes"] if s["counts"] is not None},
                         {"different_checkpoint_pending_review"})

    def test_partial_inputs(self):
        with self.assertRaisesRegex(ValueError, "both pins"):
            skill_tree.build(self.core, self.p, self.p["report_sha256"])

    def test_tampered_grade(self):
        self.g["total"] = 5
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            self.build()

    def test_tampered_preflight(self):
        self.p["question_count"] = 5
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            self.build()

    def test_binding_mismatch_even_repinned(self):
        self.g["answer_key_sha256"] = "0"*64
        repin(self.g)
        with self.assertRaisesRegex(ValueError, "binding mismatch"):
            self.build()

    def test_invalid_claims_even_repinned(self):
        self.g["examiner_independence_verified"] = True
        repin(self.g)
        with self.assertRaisesRegex(ValueError, "incompatible evidence"):
            self.build()

    def test_totals_mismatch(self):
        self.g["counts"]["correct_answer"] += 1
        repin(self.g)
        with self.assertRaisesRegex(ValueError, "do not reconcile"):
            self.build()

    def test_scope_mismatch(self):
        self.g["by_scope"][0]["task"] = "pos"
        repin(self.g)
        with self.assertRaisesRegex(ValueError, "do not reconcile"):
            self.build()

    def test_duplicate_scope(self):
        self.g["by_scope"].append(self.g["by_scope"][0])
        repin(self.g)
        with self.assertRaisesRegex(ValueError, "duplicate grade"):
            self.build()

    def test_boolean_counts(self):
        self.g["counts"]["correct_answer"] = True
        repin(self.g)
        with self.assertRaisesRegex(ValueError, "invalid outcome"):
            self.build()

    def test_stable_and_read_only(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            p, g, db = (root / n for n in ("p.json", "g.json", "lessons.sqlite"))
            p.write_text(json.dumps(self.p), encoding="utf-8")
            g.write_text(json.dumps(self.g), encoding="utf-8")
            core, _ = learning_core.transact(db, list(self.core.events.values()))
            before = {f.name: f.read_bytes() for f in root.iterdir()}
            r = skill_tree.run(db, p, self.p["report_sha256"], g, self.g["report_sha256"], core.head)
            self.assertEqual(r, self.build())
            self.assertEqual(before, {f.name: f.read_bytes() for f in root.iterdir()})
            self.assertNotIn("Sitzplatz", json.dumps(r))
            self.assertEqual(r["authorization"], "none")
            self.assertFalse(r["activated"])
            self.assertFalse(r["promoted"])
            digest = r.pop("report_sha256")
            self.assertEqual(digest, commitment(r))

    def test_cli_demo_and_personal_empty(self):
        with tempfile.TemporaryDirectory() as work:
            for args in (["--demo"], []):
                out = StringIO()
                with patch("sys.argv", ["ai_core.py", "--home", work, "skills", *args]), redirect_stdout(out):
                    ai_core.main()
                result = json.loads(out.getvalue())
                if args:
                    self.assertEqual(result, skill_tree.demo())
                else:
                    self.assertEqual(result["counts"]["verified_skills"], 0)
                    self.assertEqual(result["decision"], "awaiting_competence_evidence")
            self.assertEqual(list(Path(work).iterdir()), [])
