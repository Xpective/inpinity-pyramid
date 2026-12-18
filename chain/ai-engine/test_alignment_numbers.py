import json
from pathlib import Path
import tempfile
import unittest

from knowledge.alignment_numbers import (BATCH, SOURCES, build, experiment, read_artifact,
                                         verify_batch)
from knowledge.statistical_control import experiment as reference
from knowledge_search import search
from learning_cycle import persist
from pyramid_language import commitment, load_genesis


class NumericTests(unittest.TestCase):
    def setUp(self):
        path = Path(__file__).parent / "datasets" / "sense_groups.json"
        self.groups = json.loads(path.read_text(encoding="utf-8"))

    def test_reference_controls(self):
        pi, phi = load_genesis()
        for source in SOURCES:
            for t in ("1", "13", "141", "9999999"):
                expected = reference(pi, phi, t, rows=8, source=source, trials=13, seed=1)
                n, k = experiment(pi, phi, [t], rows=8, trials=13)[source, t]
                self.assertEqual(n, expected["observed"])
                self.assertEqual((1+k)/14, expected["p_upper"])

    def test_no_wrap(self):
        self.assertEqual(experiment("1234", "1234", ["12"], 2, 1)["pi", "12"], (0, 1))

    def test_reverse_overlap_and_hybrid(self):
        for source in SOURCES:
            for t in ("11", "21", "121"):
                pi, phi = "011111211", "021212121"
                expected = list(search(pi, phi, t, rows=3, source=source, reverse=True))
                self.assertEqual(experiment(pi, phi, [t[::-1]], 3, 1)[source, t[::-1]][0], len(expected))

    def test_batch_and_tamper(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            ids = [persist(directory, {"schema": 1, "kind": "sense-alignment-review", "group": g})
                   for g in self.groups]
            digest = persist(directory, {"schema": 1, "kind": "sense-alignment-batch", "reports": ids})
            verify_batch(directory, digest, self.groups)
            with self.assertRaises(ValueError):
                verify_batch(directory, digest, self.groups[::-1])
            (directory / (ids[-1]+".json")).write_text("{}")
            with self.assertRaises(ValueError):
                verify_batch(directory, digest, self.groups)
            with self.assertRaises(ValueError):
                read_artifact(directory, "../x")

    def test_family_and_replay(self):
        report = build(self.groups, BATCH, trials=7)
        self.assertEqual(len(report["words"]), 28)
        self.assertEqual(report["family_size"], 336)
        self.assertEqual([w["encoding"]["sum"] for w in report["words"][:4]], [33,54,93,13])
        self.assertTrue(all(r["adjusted_numerator"] == 8 for r in report["results"]))
        self.assertEqual(commitment(report), commitment(build(self.groups, BATCH, trials=7)))

    def test_budget(self):
        for rows, trials in ((0, 10), (31, 1), (1, 0), (1, 10000)):
            with self.assertRaises(ValueError):
                experiment("1", "1", ["1"], rows, trials)
