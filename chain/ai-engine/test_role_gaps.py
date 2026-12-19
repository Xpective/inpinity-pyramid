import json
import sqlite3
from contextlib import closing
import subprocess
import sys
import unittest

import test_role_relations as fixtures
from ai_core import DATA
from knowledge import links, role_gaps as gaps, role_relations, role_exercises, role_plausibility, syntax_review
from pyramid_language import commitment


class GapTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.RelationsTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()

    def report(self):
        return self.f.f.f.f.f.stage("gaps", pin=self.f.f.f.f.pin)

    def test_binding(self):
        r = self.report()
        self.assertEqual(r["relations_sha256"], self.f.report()["report_sha256"])
        self.assertEqual(r.pop("report_sha256"), commitment(r))
        self.assertFalse(r["automatic_learning"] or r["activated"])

    def test_modified(self):
        r = self.f.report()
        r["rows"][0]["exact_count"] += 1
        with self.assertRaises(ValueError):
            gaps.build(r)

    def full(self):
        fixture = self.f.f.f
        engine = fixture.f.f.engine
        head, events = syntax_review.ledger(engine.path.with_name("syntax-reviews.sqlite"))
        with closing(sqlite3.connect(fixture.home / "dictionaries.sqlite")) as db:
            items, groups, _, digest = role_exercises.generate(db, fixture.tasks, set(), set())
            path = fixture.home / "pairs.json"
            path.write_text(json.dumps(dict(schema=1, kind="dictionary-practice", contexts=items)))
            review = role_plausibility.report(db, engine.core, head, events, dict(report_sha256="fixture"),
                                              path, items, groups, digest)
            return gaps.build(role_relations.report(db, self.f.graph, review))

    def test_negation(self):
        r = self.full()
        self.assertEqual(r["exact_missing_count"], 11)
        self.assertEqual([e["number"] for e in r["events"][:2]], [5, 7])
        self.assertTrue(all(e["negated"] for e in r["events"][:2]))

    def test_direction(self):
        events = {e["number"]: e for e in self.full()["events"]}
        self.assertEqual(events[8]["direction"].split(" → "), events[9]["direction"].split(" → ")[::-1])

    def test_senses(self):
        entry = dict(senses=[dict(glosses=["worm"], synonyms=["a"]),
                             dict(glosses=["worm"], hypernyms=["b"])], truncated=True)
        w = gaps.lexical("wurm", entry, {9, 8})
        self.assertEqual(w["missing"], dict(hypernyms=[1], synonyms=[2]))
        self.assertTrue(w["truncated"])
        self.assertEqual(w["cases"], [8, 9])

    def test_empty(self):
        w = gaps.lexical("wort", dict(senses=[], truncated=False), {1})
        self.assertTrue(w["questions"])
        self.assertEqual(w["missing"]["hypernyms"], [])

    def test_counts(self):
        r = self.full()
        self.assertEqual(next(w for w in r["vocabulary"] if w["word"] == "maus")["cases"],
                         list(range(1, 12)))
        self.assertEqual(r["missing_by_field"]["hypernyms"], r["visible_senses"])

    def test_local(self):
        path = self.f.home / "learning-core" / "links.sqlite"
        self.f.edge()
        graph = links.load(path, self.f.graph.events[0])
        before = path.read_bytes()
        r = self.report()
        self.assertEqual(r["link_head"], graph.head)
        self.assertEqual(r["exact_missing_count"], 2)
        self.assertEqual(r["events"][-1]["status"], "local_support")
        self.assertNotIn("private", json.dumps(r))
        self.assertEqual(before, path.read_bytes())

    def test_packet(self):
        self.f.f.f.out.write_text("{}")
        with self.assertRaises(ValueError):
            self.report()

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.f.home), "role-exam", "gaps", "--exam-id", "new",
               "--prediction-sha256", self.f.f.f.f.pin]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.report())
