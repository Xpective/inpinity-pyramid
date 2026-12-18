import json
import subprocess
import sys
import tempfile
import unittest

from ai_core import DATA
from knowledge import contrast, learning_core
from pyramid_language import commitment


class ContrastTests(unittest.TestCase):
    def setUp(self):
        self.core = learning_core.Core()
        self.rows, self.cues = contrast.load(DATA)
        for uid in self.rows:
            self.teach(uid, uid)

    def teach(self, uid, label, source="fixture"):
        row = dict(self.rows[uid], task="sense", label=label, source=source,
                   id=str(len(self.core.events)))
        self.core.apply(row)

    def ask(self, sentence):
        return contrast.compare(self.core, self.rows, self.cues, "Bank", sentence)

    def test_comparison(self):
        before = self.core.state()
        report = contrast.report(self.core, DATA)
        self.assertEqual(report, contrast.report(self.core, DATA))
        self.assertFalse(report["activated"])
        self.assertFalse(report["independent_exam"])
        self.assertEqual(report["counts"]["baseline"], dict(correct=3, wrong=6, abstained=9))
        self.assertEqual(report["counts"]["candidate"], dict(correct=12, wrong=0, abstained=6))
        self.assertEqual(self.core.state(), before)
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))

    def test_weak(self):
        result = self.ask("Auf einer Bank.")
        self.assertEqual(result["baseline"], "bank-seat")
        self.assertIsNone(result["candidate"])

    def test_transfer(self):
        self.assertEqual(self.ask("Die Bank erhöht die Zinsen.")["candidate"], "bank-money")

    def test_competing(self):
        self.assertEqual(self.ask("Die Bank im Park zahlt Zinsen.")["reason"], "competing_cues")

    def test_corrected(self):
        self.teach("bank-money", "bank-seat")
        self.assertEqual(self.ask("Die Bank erhöht die Zinsen.")["reason"], "same_label_review_pair")
        with self.assertRaises(ValueError):
            contrast.report(self.core, DATA)
        self.teach("bank-money", "corrected")
        self.assertEqual(self.ask("Die Bank erhöht die Zinsen.")["candidate"], "corrected")

    def test_conflict(self):
        self.teach("bank-money", "other", "second")
        self.assertEqual(self.ask(self.rows["bank-money"]["sentence"])["reason"], "conflict")
        self.assertIsNone(self.ask("Die Bank erhöht die Zinsen.")["candidate"])

    def test_recall(self):
        self.assertEqual(self.ask(self.rows["bank-money"]["sentence"])["reason"], "recall")

    def test_leakage(self):
        self.core.apply(dict(id="new", source="dev", label="x", task="sense", language="de",
                             word="Bank", sentence="Ich überweise Geld an meine Bank!"))
        with self.assertRaisesRegex(ValueError, "already trained"):
            contrast.report(self.core, DATA)

    def test_empty(self):
        with self.assertRaisesRegex(ValueError, "review both"):
            contrast.report(learning_core.Core(), DATA)

    def test_cli(self):
        with tempfile.TemporaryDirectory() as home:
            output = subprocess.check_output([sys.executable, "-B", str(DATA.parent / "ai_core.py"),
                "--home", home, "contrast", "--word", "Bank", "--sentence", "Die Bank zahlt Zinsen."])
            self.assertIsNone(json.loads(output)["result"]["candidate"])

    def test_weak_cases(self):
        report = contrast.report(self.core, DATA)
        self.assertEqual(report["weak_only_cases"], [1, 4, 7, 12])
        self.assertEqual(report["competing_cases"], list(range(13, 19)))

    def test_ambiguous(self):
        for word in ("Maus", "Schloss", "Bank", "Flügel", "Birne", "Leiter"):
            result = contrast.compare(self.core, self.rows, self.cues, word, "Hier ist " + word + ".")
            self.assertIsNone(result["candidate"])
