import unittest
from linguistics.alphabets import profile
from linguistics.word_roots import root_families
from linguistics.grammar import analyze
from linguistics.phonetics import pronunciation
from linguistics.morphology import morphology
from linguistics.semantics import meanings
import json
from pathlib import Path

class LinguisticsTests(unittest.TestCase):
    def test_profiles(self):
        self.assertEqual(profile("λόγος","gr")["sum"],373)
        self.assertEqual(profile("שלום","he")["digits"],"30030640")
        with self.assertRaises(ValueError):
            profile("123","he")

    def test_annotations(self):
        entries = json.loads((Path(__file__).parent/"datasets/hebrew/seed.json").read_text(encoding="utf-8"))
        self.assertEqual(root_families(entries)[("he","שלם")],["שלם","שלום"])
        self.assertEqual(pronunciation(entries[0])["reading"],"shalom")
        self.assertEqual(morphology(entries[0])["pos"],"noun")
        self.assertEqual(meanings(entries[0])["status"],"unreviewed")
        self.assertFalse(analyze(["?"],entries,"he")[0]["known"])
