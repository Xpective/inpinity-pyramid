import unittest

import test_evidence_audit as fixtures
import sense_alignment_lab
import evidence_audit_lab
import variant_review_lab
from knowledge import variant_review as review
from knowledge.evidence_audit import inspect_gap, historical_contexts
from knowledge.sense_alignment import build as align


class VariantTests(unittest.TestCase):
    def setUp(self):
        self.fx = fixtures.AuditTests()
        self.addCleanup(self.fx.doCleanups)
        self.fx.setUp()
        self.db = self.fx.db

    def gap(self, n, lang, target, gloss, listing, kind="alt_of"):
        g = self.fx.groups[n]
        self.fx.add(lang, 20, g[lang], [{"glosses": [gloss], kind: [{"word": target}]}])
        self.fx.add("en", 20, g["en"], [], [
            {"code": "de", "word": g["de"], "sense": "test"},
            {"code": lang, "word": listing, "sense": "test"}])
        return inspect_gap(self.db, align(self.db, g), lang)

    def test_hebrew(self):
        self.fx.add("he", 21, "חוכמה", [{"glosses": ["wisdom"]}])
        gap = self.gap(3, "he", "חוכמה", "defective spelling of חוכמה.", "חוכמה \\ חָכְמָה")
        row = review.review_gap(self.db, gap)["routes"][0]
        self.assertEqual(len(row["parser_hits"]), 1)
        self.assertTrue(row["listings"][0]["split"])
        self.assertEqual(row["listings"][0]["record"]["translation"]["word"], "חוכמה \\ חָכְמָה")
        self.assertFalse(row["quoted_mentions"])

    def test_attic(self):
        self.fx.add("grc", 21, "φάος", [{"glosses": ["light"]}])
        gap = self.gap(5, "grc", "φᾰ́ος", "Attic form of φᾰ́ος (phắos, “light”)", "φάος")
        a, b = review.review_gap(self.db, gap)["routes"]
        self.assertEqual(len(a["quoted_mentions"]), 1)
        self.assertFalse(a["parser_hits"])
        self.assertEqual(b["lookup"], "φάος")
        self.assertEqual(len(b["parser_hits"]), 1)
        self.assertEqual(len(b["listings"]), 1)

    def test_quantity_only(self):
        self.assertEqual(review.without_quantity("ἀγάπη"), "ἀγάπη")
        self.assertEqual(review.without_quantity("φῶς"), "φῶς")
        self.assertEqual(review.without_quantity("ᾱ"), "α")

    def test_no_form_promotion(self):
        gap = self.gap(5, "grc", "φᾰ́ος", "form of φᾰ́ος", "φάος", kind="form_of")
        self.assertEqual(review.review_gap(self.db, gap)["routes"], [])

    def test_source_leads(self):
        self.fx.add("en", 22, "light", [], [{"word": "lieht", "code": "gmh"},
                                           {"word": "x y", "code": "goh"},
                                           {"word": "unrelated", "code": "fr"}])
        result = review.historical_forms(self.db, self.fx.groups[5])
        self.assertEqual([r["word"] for r in result["forms"]], ["lieht"])
        self.assertEqual(result["skipped"], 1)

    def test_pages(self):
        self.fx.page(2, "lieht Lieht liehtquelle wort")
        ref = historical_contexts(self.fx.hist, ["Licht"])["inventory_sha256"]
        result = review.scan(self.fx.hist, ["lieht", "wort"], ref)
        self.assertEqual(result["distinct_pages"], 1)
        self.assertEqual(result["words"]["lieht"]["occurrences"], 2)
        with self.assertRaises(ValueError):
            review.scan(self.fx.hist, ["lieht"], "wrong")

    def test_modern_page_union(self):
        ref = historical_contexts(self.fx.hist, ["Licht", "Leben"])["inventory_sha256"]
        result = review.scan(self.fx.hist, [], ref, ["Licht", "Leben"])
        self.assertEqual(result["modern_pages"], 1)
        self.assertEqual(result["distinct_pages"], 0)

    def test_private_replay(self):
        self.db.commit()
        self.fx.hist.commit()
        home, groups = self.fx.home, self.fx.groups
        batch = sense_alignment_lab.run(home, groups)["batch"]
        audit = evidence_audit_lab.run(home, groups, batch)["sha256"]
        first = variant_review_lab.run(home, groups, batch, audit)
        second = variant_review_lab.run(home, groups, batch, audit)
        self.assertEqual(first["sha256"], second["sha256"])
        self.assertTrue(second["matched_existing"])
        self.fx.page(2, "another page")
        self.fx.hist.commit()
        with self.assertRaisesRegex(ValueError, "audit replay mismatch"):
            variant_review_lab.run(home, groups, batch, audit)
