import json
import subprocess
import sys
import unittest

from ai_core import DATA
from knowledge import learning_core, practice, role_contrast as rc, sense_graph
import test_semantic_contrast as fixtures


class RoleTests(unittest.TestCase):
    def setUp(self):
        f = fixtures.SemanticTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        self.f = f
        f.add("Maus", senses=[dict(glosses=["animal"]), dict(glosses=["device"])])
        for term in "Eule Fuchs Katze Programmiererin Informatiker Grafiker Hund".split():
            f.add(term)
        for term in ["jagt", "benutzt"]:
            f.db.execute("INSERT INTO dictionary_entries VALUES('s',?,?,?)",
                         (f.db.total_changes, term, json.dumps(dict(word=term, pos="verb"))))
        f.db.commit()
        self.labels = [n["id"] for n in sense_graph.query(f.db, "Maus", "de")["nodes"]
                       if n["kind"] == "sense"]
        self.core = learning_core.Core()
        self.packet = practice.contexts(json.loads((DATA / "practice_roles_de_v6.json").read_text()))
        for i, item in enumerate(self.packet):
            self.teach(item["sentence"], i // 2)

    def teach(self, sentence, label, source="fixture"):
        self.core.apply(dict(id=str(len(self.core.events)), task="sense", word="Maus",
                             language="de", sentence=sentence, source=source, label=self.labels[label]))

    def ask(self, sentence=rc.PROBES[0]):
        return rc.run(self.core, self.f.path, "Maus", sentence)

    def test_positions(self):
        self.assertEqual(self.ask()["suggestion"]["glosses"], ["animal"])
        self.assertEqual(self.ask(rc.PROBES[2])["suggestion"]["glosses"], ["device"])
        reverse = self.ask(rc.PROBES[1])
        self.assertEqual(reverse["reason"], "opposite_position_only")
        self.assertIsNone(reverse["suggestion"])
        self.assertIsNotNone(reverse["learned"])

    def test_recall(self):
        self.assertEqual(self.ask(self.packet[0]["sentence"])["reason"], "recall")

    def test_unsupported(self):
        for text in (rc.PROBES[3], "Die Katze jagt die Maus?", "Die Katze sieht die Maus.",
                     "Die Katze jagt nicht die Maus.", "Die Katze, jagt die Maus."):
            self.assertIsNone(self.ask(text)["suggestion"])

    def test_duplicate_partner(self):
        self.core = learning_core.Core()
        for i in [2, 3]:
            self.teach(self.packet[i]["sentence"], 1)
        self.teach("Die Eule jagt die Maus.", 0)
        self.teach("Die Eule jagt eine Maus.", 0)
        self.assertEqual(self.ask()["reason"], "need_distinct_partners")

    def test_correction(self):
        self.teach("Der Hund jagt die Maus.", 1)
        self.assertEqual(self.ask()["reason"], "competing_labels")
        self.teach("Der Hund jagt die Maus.", 0)
        self.assertEqual(self.ask()["reason"], "position_hypothesis")

    def test_conflict(self):
        self.teach(self.packet[0]["sentence"], 1, "other")
        self.assertEqual(self.ask()["reason"], "review_conflicts")

    def test_known(self):
        self.assertEqual(self.ask("Die Eule jagt die Maus.")["reason"], "known_partner")

    def test_cli(self):
        home = self.f.path.parent
        learning_core.transact(home / "learning-core" / "lessons.sqlite", list(self.core.events.values()))
        before = self.core.head, self.f.path.read_bytes()
        out = subprocess.check_output([sys.executable, "-B", str(DATA.parent / "ai_core.py"),
                                       "--home", str(home), "contrast", "--roles"])
        self.assertEqual(json.loads(out), rc.run(self.core, self.f.path, None, None))
        self.assertEqual(before, (self.core.head, self.f.path.read_bytes()))
