import json
import unittest
from copy import deepcopy
from unittest.mock import patch

from native_flow_performance import BASELINE, FIELDS, compare, parse, publish


class NativeFlowPerformance(unittest.TestCase):
    def setUp(self):
        self.base = json.loads(BASELINE.read_text(encoding="utf-8"))
        self.rows = deepcopy(self.base["rows"])

    def log(self):
        return "\n".join("test.go:1: FLOW_PERF " + " ".join(
            f"{k}={row[k]}" for k in FIELDS) for row in self.rows)

    def test_exact_baseline(self):
        result = compare(self.log(), "test", self.base)
        self.assertEqual(result["warnings"], [])
        self.assertEqual(result["metrics"]["ns_per_op"]["median_change_pct"], 0)
        self.assertFalse(result["production_authorized"])

    def test_median_and_single_height(self):
        for row in self.rows:
            row["allocs_per_op"] *= 2
        self.rows[1]["ns_per_op"] *= 2
        result = compare(self.log(), "test", self.base)
        self.assertEqual(len(result["warnings"]), 2)
        self.assertEqual(result["metrics"]["ns_per_op"]["worst_height"], 110)
        with patch("builtins.print") as output:
            publish(result)
            self.assertEqual(sum("::warning" in c.args[0] for c in output.call_args_list), 2)

    def test_archive_spike_despite_stable_median(self):
        self.rows[2]["archive_us"] = 2125
        report = compare(self.log(), "test", self.base)
        self.assertEqual(report["metrics"]["archive_us"]["median_change_pct"], 0)
        self.assertEqual(len(report["warnings"]), 1)
        self.assertIn("archive_us H111", report["warnings"][0])

    def test_incomplete_or_corrupt(self):
        log = self.log()
        for bad in (log + "\n" + log, log.split("\n", 1)[1], log.replace("samples=", "samples=0 "),
                    log.replace("height=110", "height=109"), log.replace("rows=", "rows=-")):
            with self.assertRaises(ValueError):
                parse(bad)

    def test_unmatched_workload(self):
        self.rows[-1]["accounts"] += 1
        with self.assertRaisesRegex(ValueError, "workload"):
            compare(self.log(), "test", self.base)


if __name__ == "__main__":
    unittest.main()
