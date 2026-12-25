"""Replay a downloaded native candidate with a separately built SDK CLI."""
import base64
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys


def require(condition, message):
    if not condition:
        raise ValueError(message)


def verify(archive, revision, cli):
    require(re.fullmatch("[0-9a-f]{40}", revision), "revision format")
    require((archive / "source-revision.txt").read_text().strip() == revision,
            "wrong source revision")
    log = (archive / "candidate-test.log").read_text()
    expected = {
        "BuildCandidate", "StoredContractCandidate", "StoredContractRecovery",
        "ConsensusDeliveryCandidate", "NestedJournalCandidate",
        "PersistentJournalCandidate", "ReadPrecompileCandidate",
        "MonetaryDeliveryCandidate", "MonetarySnapshotCandidate",
        "FundedMigrationSnapshotCandidate", "FourProcessNetwork",
        "FourProcessMonetaryNetwork",
    }
    passed = re.findall(r"^--- PASS: TestNativeEVM(\w+) \(", log, re.M)
    require(len(passed) == len(expected) and set(passed) == expected
            and "--- FAIL:" not in log and "--- SKIP:" not in log,
            "incomplete candidate suite")
    require("Native scheduled Monetary state V1 -> V2 at height 90, four matching "
            "authenticated roots, funded principal unchanged" in log, "upgrade evidence")
    path = archive / "network/native-monetary"
    genesis = path / "genesis.json"
    pin = hashlib.sha256(genesis.read_bytes()).hexdigest()
    require(pin == (path / "genesis.sha256").read_text().strip(), "genesis mismatch")
    tx = (path / "transaction.hash").read_text().strip()

    def run(mode, args, data, reject=False):
        result = subprocess.run([cli, mode, genesis, pin, *args], input=data,
                                capture_output=True, timeout=60, check=False)
        if reject:
            require(result.returncode == 1 and result.stderr and not result.stdout,
                    "invalid evidence not cleanly rejected")
            return
        if result.returncode:
            raise RuntimeError(result.stderr[:512].decode(errors="replace"))
        return json.loads(result.stdout)

    receipt = run("--evm-native-monetary-receipt", [tx],
                  (path / "receipt-proof.json").read_bytes())
    require(receipt == json.loads((path / "receipt-cli-verified.json").read_bytes())
            and all(receipt[k] is True for k in ("ReceiptMembershipVerified",
                    "EnvelopeInclusionVerified", "FixedGenesisQuorumVerified")),
            "receipt mismatch")
    owner = receipt["Receipt"]["Relayer"]
    mode = "--evm-migration-boundary"
    raw = (path / "migration-boundary.json").read_bytes()
    result = run(mode, [owner, "90"], raw)
    require(result == json.loads((path / "migration-cli-verified.json").read_bytes())
            and result["GenesisSHA256"] == pin and result["Owner"] == owner
            and result["BeforeAppHash"] != result["AfterAppHash"]
            and (result["UpgradeHeight"], result["BeforeVersion"],
                 result["AfterVersion"]) == (90, 1, 2)
            and result["PrincipalUnits"] == "1000000000000000000000"
            and all(result[k] is True for k in ("FixedGenesisQuorumVerified",
                    "MonetaryMembershipsVerified", "CitizenPrincipalPreserved")),
            "migration mismatch")
    for record in (receipt, result):
        require(record["ProductionAuthorized"] is False
                and record["IndependentOperatorsAuthenticated"] is False, "scope")
    run(mode, [owner, "91"], raw, True)
    run(mode, [("1" if owner[0] != "1" else "2") + owner[1:], "90"], raw, True)
    for field in ("signature", "membership"):
        points = json.loads(raw)
        if field == "signature":
            signatures = points[0]["First"]["commit"]["signatures"]
            row = next(s for s in signatures if s.get("signature"))
            key = "signature"
        else:
            row, key = points[1]["Vault"], "Value"
        value = bytearray(base64.b64decode(row[key], validate=True))
        value[0] ^= 1
        row[key] = base64.b64encode(value).decode()
        run(mode, [owner, "90"], json.dumps(points).encode(), True)
    return dict(source=revision, tests=len(passed), transaction=tx,
                boundary_sha256=hashlib.sha256(raw).hexdigest(),
                verifier_sha256=hashlib.sha256(Path(cli).read_bytes()).hexdigest(),
                rejected=["height", "owner", "signature", "membership"], verified=result)


if __name__ == "__main__":
    print(json.dumps(verify(Path(sys.argv[1]), sys.argv[2], sys.argv[3]), sort_keys=True))
