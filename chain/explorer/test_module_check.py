"""Synthetic local module inventory; no network or private files."""
import unittest
from module_check import CHAIN, REQUIRED, review


class ModuleCheckTest(unittest.TestCase):
    def setUp(self):
        self.data = {
            (26657, "/status"): {"result": {"node_info": {"network": CHAIN},
                "sync_info": {"latest_block_height": "10", "catching_up": False}}},
            (1317, "/cosmos/base/tendermint/v1beta1/node_info"): {"default_node_info": {"network": CHAIN}},
            (1317, "/cosmos/upgrade/v1beta1/module_versions"): {"module_versions": [
                {"name": name, "version": "1"} for name in sorted(REQUIRED)]},
            (8001, "/api/v1/ai/studio"): {"coach": True, "research": True, "inbox": True, "visual": False},
        }

    def read(self, port, route):
        return self.data[port, route]

    def test_scope_and_visual_opt_in(self):
        result = review(self.read)
        self.assertFalse(result["production_authorized"])
        self.assertEqual(set(result["sdk_module_versions"]), REQUIRED)
        with self.assertRaisesRegex(ValueError, "Studio flags not enabled"):
            review(self.read, True)
        self.data[8001, "/api/v1/ai/studio"]["visual"] = True
        self.assertTrue(review(self.read, True)["studio_flags"]["visual"])

    def test_missing_and_duplicate(self):
        rows = self.data[1317, "/cosmos/upgrade/v1beta1/module_versions"]["module_versions"]
        row = rows.pop()
        with self.assertRaisesRegex(ValueError, "missing SDK"):
            review(self.read)
        rows.extend([row, row])
        with self.assertRaisesRegex(ValueError, "duplicate"):
            review(self.read)

    def test_rest_identity_and_zero_version(self):
        rows = self.data[1317, "/cosmos/upgrade/v1beta1/module_versions"]["module_versions"]
        rows.append({"name": "optional", "version": "0"})
        self.assertEqual(review(self.read)["sdk_module_versions"]["optional"], 0)
        self.data[1317, "/cosmos/base/tendermint/v1beta1/node_info"]["default_node_info"]["network"] = "other"
        with self.assertRaisesRegex(ValueError, "unexpected local REST chain"):
            review(self.read)

    def test_wrong_chain_and_invalid_version(self):
        node = self.data[26657, "/status"]["result"]["node_info"]
        node["network"] = "other"
        with self.assertRaisesRegex(ValueError, "unexpected local chain"):
            review(self.read)
        node["network"] = CHAIN
        self.data[1317, "/cosmos/upgrade/v1beta1/module_versions"]["module_versions"][0]["version"] = True
        with self.assertRaisesRegex(ValueError, "invalid module version"):
            review(self.read)


if __name__ == "__main__":
    unittest.main()
