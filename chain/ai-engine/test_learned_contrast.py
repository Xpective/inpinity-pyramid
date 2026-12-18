import json
import subprocess
import sys
import tempfile
import unittest

from ai_core import DATA
from knowledge import learned_contrast as lc, learning_core, practice
from pyramid_language import commitment


def packet(version):
    return practice.contexts(json.loads((DATA / f"practice_de_v{version}.json").read_text()))


class LearnedTests(unittest.TestCase):
    def setUp(self):
        self.core = learning_core.Core()
        self.teach("Im Garten wächst eine Birne.", "fruit")
        self.teach("Die Birne der Lampe glüht.", "bulb")

    def teach(self, sentence, label, source="a", language="de"):
        self.core.apply(dict(id=str(len(self.core.events)), task="sense", word="Birne",
                             language=language, sentence=sentence, source=source, label=label))

    def train(self):
        self.teach("Ich esse eine Birne im Garten.", "fruit")
        self.teach("Die Lampe braucht eine Birne.", "bulb")

    def ask(self, sentence="Die Birne im Garten."):
        return lc.report(self.core, "Birne", sentence)["result"]

    def test_packets(self):
        model = learning_core.Core()
        seen = set()
        for v in (1, 2):
            for row in packet(v):
                key = learning_core.context("sense", "de", row["word"], row["sentence"])
                self.assertNotIn(key, seen)
                seen.add(key)
                model.apply(dict(row, label=row["id"].removesuffix("-second"), source="fixture", task="sense"))
            scopes = lc.report(model)["scopes"]
            self.assertEqual(len(scopes), 6)
            self.assertTrue(all(s["transfer_possible"] == (v == 2) for s in scopes.values()))
        self.assertEqual(len(seen), 24)
        for _, sentence in json.loads((DATA / "contrast_development_v1.json").read_text()):
            self.assertNotIn(tuple(learning_core.word_dna.tokens(sentence)), {k[1] for k in seen})

    def test_sparse(self):
        self.assertEqual(self.ask()["reason"], "need_more_contexts")

    def test_agreement_not_repetition(self):
        self.teach("Im Garten wächst eine Birne!", "fruit", "b")
        self.assertEqual(self.ask()["hits"]["garten"]["contexts"], 1)

    def test_transfer(self):
        self.train()
        self.assertEqual(self.ask()["answer"], "fruit")
        self.assertEqual(self.ask("Die Birne der Lampe blinkt.")["answer"], "bulb")

    def test_competing(self):
        self.train()
        self.assertEqual(self.ask("Die Birne der Lampe im Garten.")["reason"], "competing_labels")
        self.assertEqual(self.ask("Im Garten glüht die Birne.")["reason"], "competing_labels")

    def test_weak(self):
        self.train()
        self.assertEqual(self.ask("Eine Birne im Haus.")["reason"], "no_distinctive_cue")
        self.assertEqual(self.ask("Ich esse die Birne.")["reason"], "single_context_only")

    def test_shared(self):
        self.train()
        self.teach("Im Garten leuchtet eine Birne.", "bulb")
        self.assertNotIn("garten", self.ask()["hits"])

    def test_correction(self):
        self.train()
        self.teach("Ich esse eine Birne im Garten.", "bulb")
        self.assertIsNone(self.ask()["answer"])
        self.assertEqual(self.ask("Ich esse eine Birne im Garten.")["answer"], "bulb")

    def test_conflict(self):
        self.train()
        self.teach("Im Garten wächst eine Birne.", "bulb", "b")
        self.assertEqual(self.ask()["reason"], "review_conflicts")
        self.assertEqual(self.ask("Im Garten wächst eine Birne.")["reason"], "conflict")

    def test_language(self):
        before = lc.build(self.core)
        self.teach("Im Garten esse ich eine Birne.", "fruit", language="en")
        self.assertEqual(before, lc.build(self.core))

    def test_replay(self):
        before = self.core.state()
        report = lc.report(self.core)
        self.assertEqual(report, lc.report(self.core))
        self.assertEqual(before, self.core.state())
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))
        self.assertFalse(report["activated"])

    def test_cli(self):
        with tempfile.TemporaryDirectory() as home:
            out = subprocess.check_output([sys.executable, "-B", str(DATA.parent / "ai_core.py"),
                "--home", home, "contrast", "--learned", "--word", "Bank"])
            self.assertIsNone(json.loads(out)["model"])
