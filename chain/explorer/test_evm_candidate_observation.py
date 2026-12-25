import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

from evm_candidate_observation import ArchivedReceipt


class ArchivedReceiptTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.genesis = self.root / "genesis.json"
        self.genesis.write_bytes(b"genesis fixture")
        self.proof = self.root / "receipt-proof.json"
        self.proof.write_bytes(b"proof fixture")
        self.binary = self.root / "verifier"
        self.binary.write_bytes(b"binary fixture")
        self.pin = hashlib.sha256(self.genesis.read_bytes()).hexdigest()
        self.tx = "a" * 64
        self.binary_pin = hashlib.sha256(self.binary.read_bytes()).hexdigest()
        self.reader = ArchivedReceipt(self.root, self.pin, self.tx, self.binary, self.binary_pin)
        self.doc = {"Schema": "inpinity.evm-candidate-verified.v1", "GenesisSHA256": self.pin,
                    "AppHash": "b" * 64, "BlockHash": "c" * 64, "FollowingBlockHash": "d" * 64,
                    "ReceiptMembershipVerified": True, "EnvelopeInclusionVerified": True,
                    "FixedGenesisQuorumVerified": True, "IndependentOperatorsAuthenticated": False,
                    "ProductionAuthorized": False,
                    "Receipt": {"ChainID": "inpinity-pyramid-production-genesis-test", "Height": 4,
                                "TxIndex": 0, "TxHash": self.tx, "EnvelopeHash": "e" * 64,
                                "Sender": "a" * 40, "Relayer": "b" * 40, "Contract": "c" * 40,
                                "Kind": "call", "Status": "success", "CodeHash": "f" * 64,
                                "SlotBefore": "0" * 64, "SlotAfter": "1" * 64,
                                "GasUsed": 21000, "GasLimit": 100000, "Fee": "63000"}}

    def invoke(self):
        with patch("evm_candidate_observation.subprocess.run", return_value=subprocess.CompletedProcess(
                [], 0, json.dumps(self.doc).encode(), b"")) as run:
            result = self.reader.read()
            self.assertEqual(run.call_args.args[0][-2:], [self.pin, self.tx])
            self.assertEqual(run.call_args.kwargs["input"], b"proof fixture")
            return result

    def test_exact_pins_and_historical_scope(self):
        result = self.invoke()
        self.assertTrue(result["receipt_membership_verified"])
        self.assertTrue(result["historical_only"])
        self.assertFalse(result["production_authorized"])
        self.assertEqual(result["receipt"]["Fee"], "63000")

    def test_reject_wrong_scope_and_receipt(self):
        self.doc["FixedGenesisQuorumVerified"] = False
        with self.assertRaises(ValueError):
            self.invoke()
        self.doc["FixedGenesisQuorumVerified"] = True
        self.doc["Receipt"]["TxHash"] = "2" * 64
        with self.assertRaises(ValueError):
            self.invoke()

    def test_pin_drift_and_symlink(self):
        self.binary.write_bytes(b"changed")
        with self.assertRaisesRegex(ValueError, "verifier pin"):
            self.reader.read()
        self.binary.write_bytes(b"binary fixture")
        self.proof.unlink()
        self.proof.symlink_to(self.genesis)
        with self.assertRaisesRegex(ValueError, "regular evidence"):
            self.reader.read()

    def test_busy_and_failed_verifier(self):
        self.reader.gate.acquire()
        try:
            with self.assertRaisesRegex(ValueError, "busy"):
                self.reader.read()
        finally:
            self.reader.gate.release()
        with patch("evm_candidate_observation.subprocess.run", side_effect=subprocess.CalledProcessError(1, [])):
            with self.assertRaises(subprocess.CalledProcessError):
                self.reader.read()
        self.assertTrue(self.invoke()["historical_only"])
