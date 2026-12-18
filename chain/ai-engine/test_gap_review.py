from pathlib import Path
import tempfile
import unittest

from curriculum.gap_review import build, review, summary
from gap_review_lab import run
from knowledge.context_review import contexts
from knowledge.evidence_audit import historical_contexts
from learning_cycle import persist
from pyramid_language import commitment
import test_evidence_audit as fixtures


class GapTests(unittest.TestCase):
    def setUp(self):
        fx = fixtures.AuditTests()
        fx.setUp()
        self.addCleanup(fx.doCleanups)
        for page, text in [
            (260, "enzünden mhd. fchwV. f. inzuntjan."),
            (278, "S. fiiih, ferah. Gram."),
            (298, "ferah, ferh af., ahd. ferah, ferach, ferh. Seele, Geiß, Leben."),
            (317, "fiör an. ßN. f. ferah. fiörbaugr an. Lebensring, Leben."),
            (318, "Mit d. vor. zu ferah. firina"),
            (571, "enzünden fchwV. entzünden, in Brand Jetzen.")]:
            fx.page(page, text)
        inv = historical_contexts(fx.hist, ["Leben"])["inventory_sha256"]
        scan = contexts(fx.hist, ["Leben"], ["ferah", "enzünden"], inv)
        routes = [dict(word="ferah", de="Leben", status="noun_candidate_for_review",
                       nearby_task_ids=[t["id"] for t in scan["tasks"] if t["modern_neighbors"]]),
                  dict(word="enzünden", de="Licht", status="english_pos_mismatch", nearby_task_ids=[])]
        self.parent = {"scan": scan, "routes": routes}
        self.plan = build(self.parent)
        self.submission = {"plan": commitment(self.plan), "reviewer": "test",
                           "answers": [{"id": self.plan["tasks"][0]["id"],
                                        "decision": "uncertain", "note": "Check scan"}]}

    def test_grouping(self):
        result = summary(self.plan)
        self.assertEqual((result["occurrences"], result["clusters"], result["tasks"]), (7, 6, 6))
        self.assertEqual(result["reasons"], dict(pos_mismatch=2, possible_reference=3, check_same_entry=1))
        case = next(t for t in self.plan["tasks"] if t["ref"]["page"] == 298)
        self.assertEqual(len(case["source_ids"]), 2)

    def test_reference_overrides_proximity(self):
        case = next(t for t in self.plan["tasks"] if t["ref"]["page"] == 317)
        self.assertTrue(case["near_target"])
        self.assertEqual(case["reason"], "possible_reference")

    def test_separate_windows(self):
        task = self.parent["scan"]["tasks"][0].copy()
        for key in ("start", "end", "context_start"):
            task[key] += 500
        task.pop("id")
        task["id"] = commitment(task)
        self.parent["scan"]["tasks"].append(task)
        self.assertEqual(build(self.parent)["clusters"], 7)

    def test_tamper(self):
        self.parent["scan"]["tasks"][0]["context"] = "changed"
        with self.assertRaises(ValueError):
            build(self.parent)

    def test_duplicate_source(self):
        tasks = self.parent["scan"]["tasks"]
        tasks.append(tasks[0])
        with self.assertRaises(ValueError):
            build(self.parent)

    def test_unanswered(self):
        result = review(self.plan, self.submission)
        self.assertEqual(len(result["unanswered"]), 5)
        self.assertEqual(len(result["revisit"]), 1)

    def test_invalid_reviews(self):
        answers = self.submission["answers"]
        for changes in (dict(plan="wrong"), dict(reviewer=" "), dict(answers=answers*2),
                        dict(answers=[dict(answers[0], decision="auto")])):
            with self.assertRaises(ValueError):
                review(self.plan, dict(self.submission, **changes))

    def test_replay(self):
        with tempfile.TemporaryDirectory() as tmp:
            home = Path(tmp)
            digest = persist(home / "context-reviews", self.parent)
            first = run(home, digest)
            second = run(home, digest, self.submission)
            self.assertFalse(first["matched_existing"])
            self.assertTrue(second["matched_existing"])
            self.assertEqual(first["sha256"], second["sha256"])
            self.assertEqual(second["unanswered"], 5)
