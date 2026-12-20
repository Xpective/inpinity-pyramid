import base64
import copy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest

import block_evidence as e


def h(n):
    return hashlib.sha256(str(n).encode()).hexdigest()


def genesis():
    return {"chain_id": e.NETWORK, "initial_height": "1",
            "app_state": {"pyramid": {"genesis_complete_rows": "1000",
                                      "genesis_slot_count": "1000000",
                                      "genesis_slot_root": base64.b64encode(
                                          bytes.fromhex(e.ROOT)).decode()}}}


class EvidenceTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.path = Path(self.temp.name) / "genesis.json"
        self.path.write_text(json.dumps(genesis()))
        self.latest = 150
        self.fault = None

    def rpc(self, method, **params):
        if method == "status":
            return {"node_info": {"network": e.NETWORK}, "sync_info": {
                "latest_block_height": str(self.latest), "catching_up": self.fault == "sync"}}
        if method == "genesis":
            g = genesis()
            if self.fault == "genesis":
                g["app_state"]["extra"] = True
            return {"genesis": g}
        height = params["height"]
        header = {"chain_id": e.NETWORK, "height": str(height),
                  "last_block_id": {"hash": h(height - 1)},
                  "app_hash": h(-height), "version": {"app": "0", "block": "11"}}
        if self.fault == "omitted_app":
            del header["version"]["app"]
        elif self.fault == "nonzero_app":
            header["version"]["app"] = "7"
        elif self.fault == "invalid_app":
            header["version"]["app"] = None
        if self.fault == "link" and height == 60:
            header["last_block_id"]["hash"] = h(999)
        if method == "block":
            return {"block_id": {"hash": h(height)}, "block": {"header": header}}
        if method == "commit":
            return {"canonical": self.fault != "canonical",
                    "signed_header": {"header": header, "commit": {
                        "height": str(height), "block_id": {
                            "hash": h(999) if self.fault == "commit" else h(height)}}}}
        raise AssertionError(method)

    def test_capture_default_and_explicit(self):
        bundle = e.capture(self.rpc, self.path)
        body = e.verify(bundle)
        self.assertEqual(len(body["records"]), 100)
        self.assertEqual(body["records"][0]["height"], 50)
        self.assertEqual(body["records"][-1]["height"], 149)
        self.assertEqual(body["records"][0]["prior_app_hash"], h(-50))
        self.assertEqual(e.capture(self.rpc, self.path, 50), bundle)

    def test_omitted_zero_app_version(self):
        explicit = e.capture(self.rpc, self.path)
        self.fault = "omitted_app"
        omitted = e.capture(self.rpc, self.path)
        self.assertEqual(explicit, omitted)
        self.assertTrue(all(row["app_version"] == 0
                            for row in e.verify(omitted)["records"]))

    def test_nonzero_and_invalid_app_version(self):
        self.fault = "nonzero_app"
        self.assertEqual(e.block_record(self.rpc, 50)["app_version"], 7)
        self.fault = "invalid_app"
        with self.assertRaises(ValueError):
            e.block_record(self.rpc, 50)

    def test_reject_faults(self):
        for fault in ("sync", "genesis", "link", "canonical", "commit"):
            with self.subTest(fault=fault):
                self.fault = fault
                with self.assertRaises(ValueError):
                    e.capture(self.rpc, self.path)

    def test_range_bounds(self):
        for start, count in ((1, 100), (51, 100), (2, 99), (2, 1001)):
            with self.subTest(start=start, count=count), self.assertRaises(ValueError):
                e.capture(self.rpc, self.path, start, count)

    def test_tampering_and_structural_verification(self):
        bundle = e.capture(self.rpc, self.path)
        bad = copy.deepcopy(bundle)
        bad["evidence"]["records"][4]["prior_app_hash"] = h(999)
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            e.verify(bad)
        bad = copy.deepcopy(bundle)
        bad["evidence"]["records"][4]["height"] += 1
        bad["evidence_sha256"] = e.digest(bad["evidence"])
        with self.assertRaisesRegex(ValueError, "Height gap"):
            e.verify(bad)

    def test_compare_independent_observations(self):
        a = e.capture(self.rpc, self.path)
        self.path.write_text(json.dumps(genesis(), indent=2))
        b = e.capture(self.rpc, self.path)
        self.assertNotEqual(a["evidence_sha256"], b["evidence_sha256"])
        self.assertEqual(e.compare(a, b), e.verify(a))
        changed = copy.deepcopy(b["evidence"])
        changed["records"][5]["prior_app_hash"] = h(999)
        with self.assertRaisesRegex(ValueError, "history differ"):
            e.compare(a, e.seal(changed))
        with self.assertRaises(ValueError):
            e.compare(a, e.capture(self.rpc, self.path, 49))


if __name__ == "__main__":
    unittest.main()
