import unittest

import context_review_lab
import evidence_audit_lab
import sense_alignment_lab
import test_evidence_audit as fixtures
import variant_review_lab
from knowledge.context_review import classify, contexts
from knowledge.evidence_audit import historical_contexts


class ContextReviewTests(unittest.TestCase):
    def setUp(self):
        self.fx = fixtures.AuditTests()
        self.addCleanup(self.fx.doCleanups)
        self.fx.setUp()

    def classify(self, pos="noun", label="existence", peer="existence", local="noun"):
        entry = dict(word="life", language="en", line=3, source="test", source_sha256="hash",
                     pos=pos, translations=[dict(word="ferah", code="goh", sense=label),
                                            dict(word="Leben", code="de", sense=peer)])
        linked = dict(entry, word="ferah", language="goh", pos=local)
        return classify(entry, 0, "Leben", [linked])["status"]

    def test_noun(self):
        self.assertEqual(self.classify(), "noun_candidate_for_review")

    def test_pos(self):
        self.assertEqual(self.classify(pos="verb"), "english_pos_mismatch")
        self.assertEqual(self.classify(pos=None), "unknown_english_pos")
        self.assertEqual(self.classify(local="verb"), "local_noun_unconfirmed")

    def test_labels(self):
        self.assertEqual(self.classify(label=None, peer=None), "missing_label")
        self.assertEqual(self.classify(peer="another sense"), "no_same_label_german_noun")

    def test_windows(self):
        self.fx.page(2, "ferah Leben ferahlein " + "x"*130 + " FERAH")
        ref = historical_contexts(self.fx.hist, ["Leben"])["inventory_sha256"]
        result = contexts(self.fx.hist, ["Leben"], ["ferah"], ref)
        self.assertEqual(result["counts"]["ferah"], dict(pages=1, occurrences=2, with_modern_neighbors=1))
        a, b = result["tasks"]
        self.assertNotEqual(a["id"], b["id"])
        self.assertEqual(b["context"][b["start"]-b["context_start"]:], "FERAH")
        self.assertEqual(a["modern_neighbors"][0]["word"], "Leben")

    def test_integrity(self):
        with self.assertRaisesRegex(ValueError, "inventory"):
            contexts(self.fx.hist, ["Licht"], ["ferah"], "wrong")
        self.fx.hist.execute("UPDATE historical_pages SET text='changed'")
        with self.assertRaisesRegex(ValueError, "digest"):
            contexts(self.fx.hist, ["Licht"], ["ferah"], "wrong")

    def test_no_self_match(self):
        ref = historical_contexts(self.fx.hist, ["Licht"])["inventory_sha256"]
        result = contexts(self.fx.hist, ["Licht"], ["Licht"], ref)
        for task in result["tasks"]:
            self.assertEqual(len(task["modern_neighbors"]), 1)
            self.assertNotEqual(task["modern_neighbors"][0]["start"], task["start"])

    def test_replay(self):
        self.fx.add("en", 21, "light", [], [{"word": "enzünden", "code": "gmh"}])
        self.fx.page(2, "Licht enzünden")
        self.fx.db.commit()
        self.fx.hist.commit()
        home, groups = self.fx.home, self.fx.groups
        batch = sense_alignment_lab.run(home, groups)["batch"]
        audit = evidence_audit_lab.run(home, groups, batch)["sha256"]
        parent = variant_review_lab.run(home, groups, batch, audit)["sha256"]
        first = context_review_lab.run(home, parent, audit)
        second = context_review_lab.run(home, parent, audit)
        self.assertEqual(first["sha256"], second["sha256"])
        self.assertTrue(second["matched_existing"])
        self.assertEqual(first["tasks"], 1)
        self.assertEqual(first["routes"][0]["near_target"], 1)
        self.assertEqual(first["routes"][0]["status"], "unknown_english_pos")
        self.fx.db.execute("DELETE FROM dictionary_entries WHERE source='en' AND line=21")
        self.fx.db.commit()
        with self.assertRaisesRegex(ValueError, "listing changed"):
            context_review_lab.run(home, parent, audit)
