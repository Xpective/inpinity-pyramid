from pathlib import Path
import tempfile
import unittest

import test_gap_review as fixtures
from historical_revision_lab import run, replay
from knowledge.historical_revision import build, revise, summary
from learning_cycle import persist
from pyramid_language import commitment


class RevisionTests(unittest.TestCase):
    def setUp(self):
        self.fx = fixtures.GapTests()
        self.fx.setUp()
        self.addCleanup(self.fx.doCleanups)
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.home = Path(temp.name)
        self.parent = self.fx.parent
        self.plan = self.fx.plan
        self.context_id = persist(self.home / "context-reviews", self.parent)
        self.plan_id = persist(self.home / "gap-reviews", self.plan)
        import sqlite3
        self.db = sqlite3.connect(self.home / "historical.sqlite")
        self.addCleanup(self.db.close)
        self.db.execute("CREATE TABLE historical_pages(pdf,page,source,text,digest)")
        seen = set()
        for task in self.parent["scan"]["tasks"]:
            ref = task["ref"]
            if ref["page"] in seen:
                continue
            seen.add(ref["page"])
            self.db.execute("INSERT INTO historical_pages VALUES(?,?,?,?,?)",
                            (ref["pdf_sha256"], ref["page"], ref["source"], task["context"], ref["text_sha256"]))
        self.db.commit()
        self.graph = build(self.db, self.parent, self.plan)
        self.event = dict(parent=commitment(self.graph), node=summary(self.graph)["reading_questions"][0]["node"],
                          reviewer="fixture", decision="propose", reading="Geist",
                          locator="fixture 298", note="example only")

    def test_graph(self):
        counts = summary(self.graph)["counts"]
        self.assertEqual((counts["page"], counts["case"], counts["occurrence"]), (6, 6, 7))
        self.assertEqual(counts["reading_question"], 1)
        self.assertEqual(sum(r == "possible_reference" for _, r, _ in self.graph["edges"]), 3)
        for a, _, b in self.graph["edges"]:
            self.assertIn(a, self.graph["nodes"])
            self.assertIn(b, self.graph["nodes"])

    def test_original(self):
        before = commitment(self.graph)
        revise(self.graph, self.graph, self.event)
        self.assertEqual(before, commitment(self.graph))
        self.assertEqual(self.graph["nodes"][self.event["node"]]["value"]["original"], "Geiß")

    def test_mismatch(self):
        self.db.execute("UPDATE historical_pages SET text='changed' WHERE page=298")
        with self.assertRaisesRegex(ValueError, "page mismatch"):
            build(self.db, self.parent, self.plan)

    def test_plan_replay(self):
        with self.assertRaisesRegex(ValueError, "plan replay"):
            build(self.db, self.parent, dict(self.plan, clusters=0))

    def test_event_rules(self):
        for changes in (dict(parent="stale"), dict(node="missing"), dict(locator=" "),
                        dict(reading="Geiß"), dict(decision="retain"), dict(decision="supports")):
            with self.assertRaises(ValueError):
                revise(self.graph, self.graph, dict(self.event, **changes))

    def test_case(self):
        case = next(i for i, n in self.graph["nodes"].items() if n["kind"] == "case")
        event = dict(self.event, node=case, decision="uncertain", reading="")
        self.assertEqual(revise(self.graph, self.graph, event)["event"], event)
        with self.assertRaises(ValueError):
            revise(self.graph, self.graph, dict(event, reading="rewrite"))

    def test_cli_chain(self):
        args = (self.home, self.context_id, self.plan_id)
        first = run(*args, event=self.event)
        second = run(*args, head=first["head"], event=dict(self.event, parent=first["head"],
                                                           decision="uncertain", reading=""))
        self.assertEqual(second["annotations"], 2)
        self.assertEqual(run(*args, head=second["head"]), second)
        self.assertTrue(second["matched_existing"])
        self.assertFalse(first["matched_existing"])
        self.assertEqual(run(*args)["annotations"], 0)

    def test_altered_event(self):
        record = revise(self.graph, self.graph, self.event)
        digest = persist(self.home, dict(record, status="approved"))
        with self.assertRaisesRegex(ValueError, "replay mismatch"):
            replay(self.home, self.graph, digest)
