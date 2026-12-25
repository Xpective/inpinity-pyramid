import copy
import json
import unittest

import evm_candidate_graph as graph


class CandidateGraphTest(unittest.TestCase):
    def fixture(self):
        rows = [{"Path": graph.MAIN, "Main": True, "GoVersion": "1.26.12"}]
        rows += [{"Path": p, "Version": v} for p, v in graph.CORE.items()]
        rows += [{"Path": graph.ETH, "Version": "v1.17.8", "Replace": {
            "Path": graph.FORK, "Version": "v1.17.2-cosmos-0", "Sum": "h1:fixture"}}]
        return rows

    def observe(self, rows):
        return graph.observe("\n".join(json.dumps(row) for row in rows))

    def test_order_and_runner_paths(self):
        rows = self.fixture()
        original = self.observe(rows)
        for row in rows:
            row["Dir"] = "/different/runner/path"
            row["GoMod"] = "/different/go.mod"
        rows[-1]["Replace"]["Dir"] = "/other/cache"
        self.assertEqual(original, self.observe(list(reversed(rows))))
        self.assertFalse(original["production_authorized"])

    def test_changed_checksum_changes_pin(self):
        rows = self.fixture()
        before = self.observe(rows)["sha256"]
        rows[-1]["Replace"]["Sum"] = "h1:changed"
        self.assertNotEqual(before, self.observe(rows)["sha256"])

    def test_invalid_graphs(self):
        rows = self.fixture()
        cases = [rows + [rows[-1]], rows[1:], rows[:-1]]
        bad = copy.deepcopy(rows)
        bad[1]["Version"] = "v0.0.1"
        cases.append(bad)
        bad = copy.deepcopy(rows)
        bad[-1]["Replace"] = {"Path": "../local"}
        cases.append(bad)
        bad = copy.deepcopy(rows)
        bad[-1]["Error"] = {"Err": "download failed"}
        cases.append(bad)
        for case in cases:
            with self.subTest(case=case), self.assertRaises(ValueError):
                self.observe(case)
