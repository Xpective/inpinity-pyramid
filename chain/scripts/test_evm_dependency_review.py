import copy
import unittest

import evm_dependency_review as review


class DependencyReviewTest(unittest.TestCase):
    def fixture(self):
        req = {name: "v1.0.0" for name in review.CORE}
        req[review.ETH] = "v1.16.8"
        native = {"go": "1.26.11", "sha256": "a"*64, "requirements": req, "replacements": []}
        ref = copy.deepcopy(native)
        ref["go"] = "1.26.12"
        ref["requirements"][review.ETH] = "v1.17.8"
        ref["replacements"] = [{"Old": {"Path": review.ETH},
                                "New": {"Path": "github.com/cosmos/go-ethereum", "Version": "v1.17.2-cosmos-0"}}]
        return native, ref

    def test_compare_reports_fork_and_patch_difference(self):
        native, ref = self.fixture()
        result = review.compare(native, ref)
        self.assertTrue(result["go_toolchain_differs"])
        self.assertTrue(result["ethereum_differs"])
        self.assertFalse(result["resolved_graph_verified"])
        self.assertFalse(result["production_authorized"])
        self.assertEqual(result["ethereum"]["reference"]["Path"], "github.com/cosmos/go-ethereum")

    def test_reject_core_drift_and_replacement(self):
        native, ref = self.fixture()
        core = review.CORE[0]
        ref["requirements"][core] = "v2.0.0"
        with self.assertRaisesRegex(ValueError, "core dependency drift"):
            review.compare(native, ref)
        native, ref = self.fixture()
        ref["replacements"].append({"Old": {"Path": core}, "New": {"Path": "../local"}})
        with self.assertRaisesRegex(ValueError, "core dependency drift"):
            review.compare(native, ref)
