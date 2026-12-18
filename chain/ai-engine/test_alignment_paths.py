import json
from pathlib import Path
import unittest
from unittest.mock import patch

from knowledge import alignment_numbers, alignment_paths as lab
from knowledge.statistical_control import experiment as reference
from knowledge_search import search
from pyramid_language import commitment, load_genesis


class PathTests(unittest.TestCase):
    def test_partition(self):
        for rows in (1, 2, 7, 30):
            for mode in lab.MODES:
                slots, spans = lab.layout(rows, mode)
                self.assertEqual(sorted(slots), list(range(rows**2)))
                self.assertEqual(sum(n for _, n in spans), rows**2)
                self.assertEqual(lab.allowed(spans, 1).bit_count(), rows**2)

    def test_no_cross_path(self):
        for mode in lab.MODES:
            slots, spans = lab.layout(5, mode)
            pi = ["0"] * 25
            end = spans[0][1]
            pi[slots[end-1]], pi[slots[end]] = "1", "2"
            result = lab.experiment("".join(pi), "0"*25, ["12"], 5, 1)
            self.assertEqual(result[mode, "pi", "12"], [0, 1])

    def test_reference_shuffles(self):
        pi, phi = load_genesis()
        terms = ["1", "31", "14", "111", "9999999"]
        stats = lab.experiment(pi, phi, terms, 6, 9)
        for (mode, source, term), (hits, k) in stats.items():
            baseline = reference(pi, phi, term, rows=6, mode=mode, source=source, trials=9)
            self.assertEqual(baseline["observed"], hits)
            self.assertEqual(baseline["p_upper"], (1+k)/10)

    def test_reverse_overlap(self):
        pi, phi = "1"*25, "21"*12+"2"
        stats = lab.experiment(pi, phi, ["11", "21"], 5, 2)
        for (mode, source, term), (hits, _) in stats.items():
            matches = list(search(pi, phi, term[::-1], rows=5, mode=mode, source=source, reverse=True))
            self.assertEqual(len(matches), hits)

    def test_limits_and_parent(self):
        with self.assertRaises(ValueError):
            lab.build({"batch": lab.BATCH})
        for n in (0, 30000, True):
            with self.assertRaises(ValueError):
                lab.experiment("1", "1", ["1"], 1, n)
        for terms in ([], ["-1"], ["1"*385]):
            with self.assertRaises(ValueError):
                lab.experiment("1", "1", terms, 1, 2)

    def test_family(self):
        groups = json.loads((Path(__file__).parent / "datasets" / "sense_groups.json").read_text())
        base = alignment_numbers.build(groups, lab.BATCH, trials=2)
        with patch.object(lab, "V1", commitment(base)):
            result = lab.build(base, trials=2)
        self.assertEqual(result["family_size"], 1344)
        self.assertEqual(lab.summary(result)["with_hits"]["row"], 152)
        self.assertEqual(lab.summary(result)["adjusted_at_or_below_005"], 0)
        self.assertLessEqual(1344/(lab.TRIALS+1), 0.05)
