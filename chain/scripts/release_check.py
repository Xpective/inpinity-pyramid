"""Offline initial Genesis inspection for a trusted local chaind executable."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

from block_evidence import ROOT, digest, number, require
from rule_window import local_reference
from scripts.build_provenance import build_trail, verify_trail
from scripts.export_identity import build_identity
from scripts.preflight import validate_production_profile

REPO = Path(__file__).resolve().parents[2]
BASE = REPO / "artifacts/genesis"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def unique(pairs):
    obj = dict(pairs)
    require(len(obj) == len(pairs), "Duplicate JSON key")
    return obj


CONTRACT = REPO / "chain/app/testdata/genesis_contract_v1.json"


def check_versions(doc, compiled):
    contract = json.loads(CONTRACT.read_bytes(), object_pairs_hook=unique)
    require(contract["schema"] == "inpinity.genesis-contract.v1", "Unknown contract")
    state = doc["app_state"]["pyramid"]
    params = doc.get("consensus", {}).get("params", {})
    legacy = doc.get("consensus_params", {})
    versions = [number(p.get("version", {}).get("app", 0)) for p in (params, legacy) if p]
    require(len(set(versions)) <= 1, "Conflicting consensus versions")
    actual = dict(block=number(compiled["block"]), app=versions[0] if versions else 0,
                  pyramid=number(compiled["modules"]["pyramid"]), genesis=number(state["schema_version"]))
    require(actual == contract["versions"], "Unsupported Genesis and protocol combination")


def decode_archive(value, size):
    require(type(size) is int and 0 < size <= 1_000_000 and type(value) is str
            and len(value) == 4*((size+2)//3), "Unexpected compressed archive length")
    raw = base64.b64decode(value, validate=True)
    require(len(raw) == size, "Compressed size mismatch")
    return raw


def bank_summary(bank, denom):
    """Check all initial SDK balances before gentx execution."""
    def amounts(coins):
        require(type(coins) is list, "Invalid coin list")
        values = {}
        for coin in coins:
            name, amount = coin["denom"], coin["amount"]
            require(type(name) is str and re.fullmatch(r"[a-zA-Z][a-zA-Z0-9/:._-]{2,127}", name)
                    and name not in values, "Invalid or duplicate coin")
            require(type(amount) is str and re.fullmatch("[1-9][0-9]{0,77}", amount)
                    and int(amount).bit_length() <= 256, "Invalid coin amount")
            values[name] = int(amount)
        return values

    owners, totals = set(), {}
    require(type(bank["balances"]) is list, "Invalid bank balances")
    for record in bank["balances"]:
        address = record["address"]
        require(type(address) is str and address and address not in owners, "Invalid or duplicate owner")
        owners.add(address)
        for name, amount in amounts(record["coins"]).items():
            totals[name] = totals.get(name, 0) + amount
            require(totals[name].bit_length() <= 256, "Supply overflow")
    require(denom in totals, "Missing native balance")
    declared = amounts(bank.get("supply", []))
    require(not declared or declared == totals, "Declared supply differs from balances")
    return dict(owners=len(owners), declared=bool(declared),
                supply={name: str(value) for name, value in sorted(totals.items())})


def check_state(doc, network, denom, rules, compiled, trail):
    require(re.fullmatch(r"[a-zA-Z0-9._-]{1,50}", network) and doc["chain_id"] == network,
            "Unexpected chain ID")
    require(re.fullmatch(r"[a-zA-Z][a-zA-Z0-9/:._-]{2,127}", denom), "Invalid denomination")
    check_versions(doc, compiled)
    state = doc["app_state"]
    gov = state["gov"]["params"]
    coins = gov["min_deposit"]
    require(isinstance(coins, list) and coins and
            state["staking"]["params"]["bond_denom"] == state["mint"]["params"]["mint_denom"] == denom
            and all(c["denom"] == denom for c in coins + gov.get("expedited_min_deposit", [])),
            "Staking, mint or governance denomination mismatch")
    modules = compiled["modules"]
    require(compiled["schema"] == "inpinity.compiled.v1" and compiled["go"] and compiled["app_version"]
            and all(type(v) is int and v >= 0 for v in modules.values())
            and modules["pyramid"] == rules["pyramid_module_version"]
            and {"bank", "staking", "gov", "mint"} <= modules.keys(), "Compiled profile mismatch")
    p = state["pyramid"]
    require(number(p["schema_version"]) == 1 and number(p["genesis_complete_rows"]) == 1000 and
            number(p["genesis_slot_count"]) == 1_000_000 and
            base64.b64decode(p["genesis_slot_root"], validate=True).hex() == ROOT == trail["genesis_slot_root"],
            "Genesis geometry or root mismatch")
    payloads = {s["kind"]: s["payload"] for s in trail["steps"]}
    for name, integer in (("pi", "3"), ("phi", "1")):
        packed = decode_archive(p[name+"_digits_gzip"], payloads[name+"_compressed_artifact"]["bytes"])
        plain = payloads[name+"_uncompressed_digits"]
        require(p[name+"_integer_part"] == integer and
                number(p[name+"_digits_uncompressed_length"]) == plain["bytes"] == 1_000_000 and
                base64.b64decode(p[name+"_digits_sha256"], validate=True).hex() == plain["sha256"]
                and payloads[name+"_compressed_artifact"] == {"sha256": sha(packed), "bytes": len(packed)},
                "Genesis archive mismatch")


def provenance(extra=()):
    def git(*args):
        return subprocess.check_output(["git", *args], cwd=REPO, text=True, timeout=15).strip()
    commit = git("rev-parse", "HEAD")
    files = ["scripts/gen_genesis.py", "scripts/build_production_genesis.py", "chain/go.mod",
             "chain/go.sum", "chain/app/testdata/rules_v1.json", "chain/app/testdata/genesis_contract_v1.json", "scripts/genesis_merkle.py"]
    files += ["artifacts/genesis/"+name for name in
              ("manifest.json", "pi_dec.bin.gz", "phi_dec.bin.gz", "pi_int.txt", "phi_int.txt")]
    files += list(extra)
    hashes, sizes = {}, {}
    for path in files:
        require(git("hash-object", "--no-filters", path) == git("rev-parse", commit+":"+path),
                "Release input differs from Git")
        data = (REPO/path).read_bytes()
        hashes[path], sizes[path] = sha(data), len(data)
    return {"checkout": commit, "files_sha256": hashes, "files_bytes": sizes}


def inspect(genesis, binary, network, denom, pin=None, proof_pin=None):
    with genesis.open("rb") as stream:
        raw = stream.read(64*1024*1024+1)
    require(len(raw) <= 64*1024*1024, "Oversized Genesis")
    doc = json.loads(raw, object_pairs_hook=unique)
    rules = local_reference()
    proof_contract = None
    if proof_pin is not None:
        import merkle_freeze_candidate as freeze
        source = provenance(("chain/scripts/merkle_freeze_candidate.py",
                             "chain/x/pyramid/merkle/testdata/freeze_candidate_v1.json"))
        proof_contract = freeze.inspect(proof_pin)
        require(proof_contract["corpus_sha256"] == source["files_sha256"][
            "chain/x/pyramid/merkle/testdata/freeze_candidate_v1.json"], "proof corpus source mismatch")
    else:
        source = provenance()
    trail = build_trail(BASE)
    require(verify_trail(trail), "Bad provenance trail")
    identity = build_identity(network, rules["leaf_encoding_version"], BASE)
    validate_production_profile(identity, BASE)
    require(identity["genesis_slot_root"] == ROOT, "Wrong identity root")
    with tempfile.TemporaryDirectory() as folder:
        home = Path(folder)
        target = home / "config/genesis.json"
        target.parent.mkdir()
        target.write_bytes(raw)
        exe = binary.resolve(strict=True)
        with exe.open("rb") as stream:
            binary_size = os.fstat(stream.fileno()).st_size
            binary_sha = hashlib.file_digest(stream, "sha256").hexdigest()
        def run(*args):
            return subprocess.check_output([exe, *args, "--home", home], cwd=home, timeout=60,
                                           stderr=subprocess.DEVNULL,
                                           env={"HOME": folder, "TMPDIR": folder, "PATH": os.environ["PATH"]})
        compiled = json.loads(run("release-profile"), object_pairs_hook=unique)
        check_state(doc, network, denom, rules, compiled, trail)
        bank = bank_summary(doc["app_state"]["bank"], denom)
        run("genesis", "validate")
    body = dict(schema="inpinity.release-check.v1", identity=identity, provenance=trail, source=source,
                bank=bank, genesis_bytes=len(raw), binary_bytes=binary_size,
                genesis_sha256=sha(raw), binary_sha256=binary_sha, compiled=compiled, denom=denom)
    if proof_contract is not None:
        body["proof_contract"] = proof_contract
    return report(body, pin)


def report(body, pin=None):
    fingerprint = digest(body)
    require(pin is None or pin == fingerprint, "Release fingerprint mismatch")
    return {"status": "MATCH" if pin else "OBSERVED", "fingerprint": fingerprint, "release": body,
            "inspection_python": sys.version.split()[0]}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--genesis", required=True, type=Path)
    parser.add_argument("--binary", required=True, type=Path, help="Trusted local chaind only")
    parser.add_argument("--chain-id", required=True)
    parser.add_argument("--denom", required=True)
    parser.add_argument("--expect", help="Independently supplied release fingerprint")
    parser.add_argument("--proof-contract", help="Externally supplied draft proof descriptor SHA-256")
    args = parser.parse_args()
    try:
        result = inspect(args.genesis, args.binary, args.chain_id, args.denom, args.expect, args.proof_contract)
        print(json.dumps(result, indent=2, sort_keys=True))
    except (OSError, ValueError, TypeError, KeyError, AttributeError, subprocess.SubprocessError) as err:
        reason = str(err) if type(err) is ValueError and len(str(err)) < 100 else type(err).__name__
        print(json.dumps({"status": "FAIL", "reason": reason}), file=sys.stderr)
        sys.exit(1)
