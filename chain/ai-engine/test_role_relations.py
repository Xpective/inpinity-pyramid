import json
import sqlite3
import subprocess
import sys
import unittest
from contextlib import closing

import test_role_plausibility as fixtures
from ai_core import DATA
from knowledge import links, role_relations as rr, sense_graph


class RelationsTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.PlausibilityTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.home = self.f.f.home
        self.graph = links.Graph()
        self.text = "Der Bussard jagt eine Maus."
        self.row = dict(number=2, sentence=self.text, subject="bussard", object="maus",
                        negation=[], review="review_sense")

    def report(self):
        return self.f.f.f.f.stage("relations", pin=self.f.f.f.pin)

    def edge(self, **kw):
        data = dict(language="de", target_language="de", subject="Bussard", value="Maus",
                    predicate="jagt", source="reviewer", locator="private", sentence=self.text)
        self.graph.append(links.edge(**dict(data, **kw)))

    def check(self):
        return rr.check(self.row, rr.event_index(self.graph))

    def test_scoped(self):
        self.edge(sentence="")
        self.edge(sentence="Der Bussard jagt die Maus.")
        self.assertEqual(self.check()["general_count"], 1)
        self.assertEqual(self.check()["status"], "no_exact_claim")

    def test_reverse(self):
        self.edge(subject="Maus", value="Bussard")
        self.assertEqual(self.check()["reverse_count"], 1)
        self.assertEqual(self.check()["exact_count"], 0)

    def test_stances(self):
        self.edge()
        self.assertEqual(self.check()["status"], "local_support")
        self.edge(source="other", stance="denies")
        self.assertEqual(self.check()["status"], "contested")
        self.edge(stance="withdraw")
        self.assertEqual(self.check()["status"], "local_denial")
        self.assertFalse(self.check()["event_verified"])

    def test_language_predicate(self):
        self.edge(target_language="en")
        self.edge(predicate="ist")
        self.assertEqual(self.check()["exact_count"], 0)

    def test_negation(self):
        self.row.update(sentence="Der Bussard jagt keine Maus.", negation=["keine"])
        self.edge(sentence=self.row["sentence"])
        self.assertEqual(self.check()["status"], "review_negation")

    def test_sense_boundaries(self):
        with closing(sqlite3.connect(self.home / "dictionaries.sqlite")) as db:
            payload = dict(word="Maus", pos="noun", hypernyms=[dict(word="Ignored")],
                           senses=[dict(hypernyms=[dict(word="Tier"), dict(word="Tier"),
                                                  dict(word="Animal", lang_code="en")]),
                                   dict(synonyms=[dict(word="Computermaus")])])
            db.execute("UPDATE dictionary_entries SET payload=? WHERE normalized='maus'", (json.dumps(payload),))
            result = rr.lexical(db, "maus")["senses"]
            ids = [n["id"] for n in sense_graph.query(db,"Maus","de")["nodes"] if n["kind"]=="sense"]
            self.assertEqual([s["sense_id"] for s in result], ids)
            self.assertEqual(result[0]["hypernyms"], ["tier"])
            self.assertNotIn("hypernyms", result[1])
            self.assertEqual(result[1]["synonyms"], ["computermaus"])

    def test_binding(self):
        r = self.report()
        self.assertEqual(r["plausibility_sha256"], self.f.assess()["report_sha256"])
        self.assertEqual(r["packet_sha256"], self.f.saved["packet_sha256"])
        self.assertFalse(r["automatic_learning"])

    def test_packet(self):
        self.f.f.out.write_text("{}")
        with self.assertRaises(ValueError):
            self.report()

    def test_local(self):
        path = self.home / "learning-core" / "links.sqlite"
        self.edge()
        graph = links.load(path, self.graph.events[0])
        before = path.read_bytes()
        r = self.report()
        self.assertEqual(r["link_head"], graph.head)
        self.assertEqual(r["rows"][1]["status"], "local_support")
        self.assertNotIn("private", json.dumps(r))
        self.assertEqual(before, path.read_bytes())

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.home), "role-exam", "relations", "--exam-id", "new",
               "--prediction-sha256", self.f.f.f.pin]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.report())
