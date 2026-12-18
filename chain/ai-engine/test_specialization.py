"""Synthetic AIC-044 profile tests; no qualification claims."""
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import examiner, learning_core, skill_tree, specialization
from pyramid_language import commitment


class SpecializationTests(unittest.TestCase):
    def setUp(self):
        self.core, _, _, _ = examiner.fixtures()
        result = examiner.demo()
        self.p, self.g = result["preflight"], result["grade"]

    def build(self, **kwargs):
        return specialization.build(self.core, self.p, self.p["report_sha256"],
                                    self.g, self.g["report_sha256"], **kwargs)

    def test_catalog_alignment(self):
        r = specialization.build(self.core)
        self.assertEqual(r["counts"], {"available_tracks": 7, "selected_tracks": 7,
                                       "selected_skills": 21, "selected_language_scopes": 33,
                                       "selected_scopes_with_evidence": 0, "verified_skills": 0,
                                       "qualified_specializations": 0})
        self.assertEqual([s["skill_id"] for p in r["profiles"] for s in p["skills"]],
                         [s["id"] for s in skill_tree.CATALOG])

    def test_prerequisites_preserved(self):
        r = specialization.build(self.core)
        plans = {s["skill_id"]: s for p in r["profiles"] for s in p["skills"]}
        for row in skill_tree.CATALOG:
            self.assertEqual(plans[row["id"]]["prerequisites"], row["prerequisites"])

    def test_only_linguist_assessment_available(self):
        r = specialization.build(self.core)
        for profile in r["profiles"]:
            for row in profile["skills"]:
                self.assertEqual(row["assessment_available"], profile["track"] == "linguist")

    def test_proposed_actions_without_evidence(self):
        r = specialization.build(self.core, track="guardian")
        a, b, c = r["profiles"][0]["skills"]
        self.assertEqual(a["suggested_actions"], ["design_independent_assessment"])
        for row in (b, c):
            self.assertIn("review_prerequisite_evidence_before_advancement", row["suggested_actions"])

    def test_evidence_scope(self):
        r = self.build(track="linguist")
        sense, pos, intent = r["profiles"][0]["skills"]
        self.assertEqual(r["counts"]["selected_scopes_with_evidence"], 2)
        self.assertEqual([x["language"] for x in sense["evidence_scopes"]], ["de", "en"])
        self.assertEqual(sense["awaiting_exam_count"], 9)
        self.assertEqual(sense["suggested_actions"],
                         ["review_pinned_exam_evidence", "prepare_independent_holdout"])
        for row in (pos, intent):
            self.assertEqual(row["awaiting_exam_count"], 11)
            self.assertEqual(row["suggested_actions"], ["prepare_independent_holdout"])

    def test_selected_language(self):
        r = self.build(track="linguist", language="de")
        self.assertEqual(r["counts"]["selected_language_scopes"], 3)
        sense = r["profiles"][0]["skills"][0]
        self.assertEqual(sense["suggested_actions"], ["review_pinned_exam_evidence"])
        self.assertEqual(sense["evidence_scopes"][0]["counts"]["correct_answer"], 1)

    def test_no_cross_language_transfer(self):
        r = self.build(track="linguist", language="he")
        self.assertEqual(r["counts"]["selected_scopes_with_evidence"], 0)
        self.assertTrue(all(not s["evidence_scopes"] for s in r["profiles"][0]["skills"]))

    def test_no_cross_track_transfer(self):
        r = self.build(track="scientist")
        self.assertEqual(r["counts"]["selected_language_scopes"], 0)
        self.assertEqual(r["counts"]["selected_scopes_with_evidence"], 0)
        self.assertIsNone(r["profiles"][0]["credential"])

    def test_different_checkpoint(self):
        self.core = learning_core.Core()
        r = self.build(track="linguist", language="de")
        self.assertEqual(r["profiles"][0]["skills"][0]["evidence_scopes"][0]["status"],
                         "different_checkpoint_pending_review")

    def test_invalid_selection(self):
        for kwargs in ({"track": "unknown"}, {"language": "de"},
                       {"track": "guardian", "language": "de"},
                       {"track": "linguist", "language": "xx"}):
            with self.assertRaises(ValueError):
                self.build(**kwargs)

    def test_invalid_evidence_rejected(self):
        self.g["total"] = 5
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            self.build()
        with self.assertRaisesRegex(ValueError, "both pins"):
            specialization.build(self.core, self.p, self.p["report_sha256"])

    def test_no_automatic_qualification(self):
        for row in self.g["by_scope"]:
            total = sum(row["counts"].values())
            row["counts"] = dict.fromkeys(row["counts"], 0)
            row["counts"]["correct_answer"] = total
        self.g["counts"] = dict.fromkeys(self.g["counts"], 0)
        self.g["counts"]["correct_answer"] = self.g["total"]
        self.g["report_sha256"] = commitment({k: v for k, v in self.g.items() if k != "report_sha256"})
        r = self.build()
        self.assertEqual(r["counts"]["qualified_specializations"], 0)
        self.assertTrue(all(not s["verified"] for p in r["profiles"] for s in p["skills"]))

    def test_binding_and_privacy(self):
        r = self.build()
        expected = skill_tree.build(self.core, self.p, self.p["report_sha256"],
                                     self.g, self.g["report_sha256"])
        self.assertEqual(r["skill_tree_sha256"], expected["report_sha256"])
        self.assertEqual(r, self.build())
        self.assertNotIn("Sitzplatz", json.dumps(r))
        self.assertEqual(r["authorization"], "none")
        self.assertTrue(all(r[k] is False for k in ("activated", "executed", "promoted")))
        self.assertEqual(r["report_sha256"], commitment({k: v for k, v in r.items() if k != "report_sha256"}))

    def test_read_only_file_and_pins(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            p, g, db = (root / n for n in ("p.json", "g.json", "lessons.sqlite"))
            p.write_text(json.dumps(self.p), encoding="utf-8")
            g.write_text(json.dumps(self.g), encoding="utf-8")
            core, _ = learning_core.transact(db, list(self.core.events.values()))
            before = {f.name: f.read_bytes() for f in root.iterdir()}
            r = specialization.run(db, p, self.p["report_sha256"], g, self.g["report_sha256"],
                                   core.head, track="linguist")
            self.assertEqual(r, self.build(track="linguist"))
            self.assertEqual(before, {f.name: f.read_bytes() for f in root.iterdir()})
            with self.assertRaises(ValueError):
                specialization.run(db, expected="0"*64)

    def test_cli_demo_and_empty(self):
        with tempfile.TemporaryDirectory() as work:
            for args in (["--demo"], []):
                out = StringIO()
                with patch("sys.argv", ["ai_core.py", "--home", work, "specialize",
                                        "--track", "linguist", "--language", "de", *args]), redirect_stdout(out):
                    ai_core.main()
                result = json.loads(out.getvalue())
                if args:
                    self.assertEqual(result, specialization.demo("linguist", "de"))
                else:
                    self.assertEqual(result["counts"]["qualified_specializations"], 0)
                    self.assertEqual(result["counts"]["selected_scopes_with_evidence"], 0)
                self.assertEqual(list(Path(work).iterdir()), [])

    def test_catalog_drift(self):
        with patch.object(specialization, "GOALS", {}):
            with self.assertRaisesRegex(ValueError, "catalog drift"):
                self.build()
