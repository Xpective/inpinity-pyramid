import unittest
from knowledge.evidence import compare


class EvidenceTests(unittest.TestCase):
    def setUp(self):
        self.c = dict(word="Bank", language="de", pos="noun", sense="seat",
                      period="modern", predicate="origin", value="A", stance="supports",
                      source="one", locator="p1", family="F", quality="primary",
                      review="accepted", reviewer="R", historical=True)

    def report(self, **changes):
        return compare("Bank", "de", [self.c, dict(self.c, **changes)])

    def test_scoped_conflict(self):
        report = self.report(stance="denies", source="two")
        self.assertEqual(report["claims"][0]["tier"], "contested")
        self.assertEqual(len(report["claims"][0]["evidence"]), 2)
        for key in ("sense", "pos", "period", "predicate"):
            rows = self.report(stance="denies", **{key: "different"})["claims"]
            self.assertEqual(len(rows), 2)
            self.assertFalse(any(r["explicit_conflict"] for r in rows))

    def test_alternatives(self):
        r = self.report(value="B")
        self.assertEqual(r["alternative_origins"][0]["values"], ["A", "B"])
        self.assertFalse(any(c["explicit_conflict"] for c in r["claims"]))

    def test_dependencies(self):
        for changes in (dict(source="copy"), dict(family="G"),
                        dict(source="two", family="G", quality="unknown")):
            self.assertEqual(self.report(**changes)["claims"][0]["tier"], "reviewed_listing")
        r = self.report(source="two", family="G")["claims"][0]
        self.assertEqual(r["tier"], "reviewed_multiple_declared_families")
        self.assertEqual(len(r["historical_records"]), 2)
        self.assertEqual(self.report(review="disputed")["claims"][0]["tier"], "review_disputed")

    def test_validation_and_replay(self):
        other = dict(self.c, source="two")
        self.assertEqual(self.report(source="two"), compare("Bank", "de", [other, self.c, other]))
        for changes in (dict(sense=" "), dict(language="en"), dict(historical="yes")):
            with self.assertRaises(ValueError):
                self.report(**changes)
