"""Read one explicitly pinned, archived EVM candidate receipt. No live RPC."""
import hashlib
import json
from pathlib import Path
import re
import subprocess
import threading

HASH = re.compile(r"[0-9a-f]{64}")
ADDRESS = re.compile(r"[0-9a-f]{40}")


def require(condition, message):
    if not condition:
        raise ValueError(message)


def read_file(path, limit):
    require(not path.is_symlink() and path.is_file(), "regular evidence file required")
    with path.open("rb") as f:
        raw = f.read(limit + 1)
    require(0 < len(raw) <= limit, "evidence size")
    return raw


class ArchivedReceipt:
    def __init__(self, directory, genesis_pin, tx_hash, verifier, verifier_pin):
        for value in (genesis_pin, tx_hash, verifier_pin):
            require(isinstance(value, str) and HASH.fullmatch(value) and value != "0" * 64,
                    "explicit nonzero pins required")
        self.directory = Path(directory).absolute()
        require(self.directory.is_dir() and not self.directory.is_symlink(), "evidence directory")
        self.genesis = self.directory / "genesis.json"
        self.proof = self.directory / "receipt-proof.json"
        self.verifier = Path(verifier).absolute()
        self.genesis_pin = genesis_pin
        self.tx_hash = tx_hash
        self.verifier_pin = verifier_pin
        self.gate = threading.Lock()
        self.check_pins()

    def check_pins(self):
        require(hashlib.sha256(read_file(self.genesis, 64 * 1024 * 1024)).hexdigest() == self.genesis_pin,
                "Genesis pin mismatch")
        require(not self.verifier.is_symlink() and self.verifier.is_file()
                and 0 < self.verifier.stat().st_size <= 512 * 1024 * 1024, "verifier file")
        with self.verifier.open("rb") as f:
            require(hashlib.file_digest(f, "sha256").hexdigest() == self.verifier_pin, "verifier pin mismatch")

    def read(self):
        require(self.gate.acquire(blocking=False), "EVM verifier busy")
        try:
            self.check_pins()
            raw = read_file(self.proof, 2 * 1024 * 1024)
            result = subprocess.run([str(self.verifier), "--evm-candidate-receipt", str(self.genesis),
                                     self.genesis_pin, self.tx_hash], input=raw, capture_output=True,
                                    timeout=10, check=True)
            require(0 < len(result.stdout) <= 16384, "verifier response size")
            v = json.loads(result.stdout)
            require(isinstance(v, dict) and v.get("Schema") == "inpinity.evm-candidate-verified.v1"
                    and v.get("GenesisSHA256") == self.genesis_pin, "verifier identity")
            require(all(v.get(k) is True for k in ("ReceiptMembershipVerified", "EnvelopeInclusionVerified",
                                                  "FixedGenesisQuorumVerified"))
                    and all(v.get(k) is False for k in ("IndependentOperatorsAuthenticated", "ProductionAuthorized")),
                    "verifier scope")
            for k in ("AppHash", "BlockHash", "FollowingBlockHash"):
                require(isinstance(v.get(k), str) and HASH.fullmatch(v[k]), "invalid header hash")
            r = v["Receipt"]
            require(isinstance(r, dict) and r.get("ChainID") == "inpinity-pyramid-production-genesis-test"
                    and r.get("TxHash") == self.tx_hash and r.get("Status") in ("success", "reverted")
                    and r.get("Kind") in ("create", "call") and type(r.get("Height")) is int
                    and 2 <= r["Height"] < 2**53 and type(r.get("TxIndex")) is int and r["TxIndex"] >= 0,
                    "receipt identity")
            for k in ("Sender", "Relayer", "Contract"):
                require(isinstance(r.get(k), str) and ADDRESS.fullmatch(r[k]), "receipt address")
            for k in ("EnvelopeHash", "CodeHash", "SlotBefore", "SlotAfter"):
                require(isinstance(r.get(k), str) and HASH.fullmatch(r[k]), "receipt hash")
            require(type(r.get("GasUsed")) is int and type(r.get("GasLimit")) is int
                    and 0 < r["GasUsed"] <= r["GasLimit"] <= 500000
                    and isinstance(r.get("Fee"), str) and re.fullmatch(r"[1-9][0-9]{0,77}", r["Fee"]),
                    "receipt gas or fee")
            return {"schema": "inpinity.explorer.evm-candidate-receipt.v1", "historical_only": True,
                    "independent_operators_authenticated": False, "production_authorized": False,
                    "fixed_genesis_quorum_verified": True, "receipt_membership_verified": True,
                    "envelope_inclusion_verified": True, "genesis_sha256": self.genesis_pin,
                    "app_hash": v["AppHash"], "block_hash": v["BlockHash"],
                    "receipt": {k: r[k] for k in ("ChainID", "Height", "TxIndex", "TxHash", "EnvelopeHash",
                                                 "Sender", "Relayer", "Contract", "Kind", "Status", "CodeHash",
                                                 "SlotBefore", "SlotAfter", "GasUsed", "GasLimit", "Fee")}}
        finally:
            self.gate.release()
