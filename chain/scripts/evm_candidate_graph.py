"""Canonical observation of the proposed native EVM module graph, not approval."""
import argparse
import hashlib
import json
from pathlib import Path

CORE = {
    "github.com/cosmos/cosmos-sdk": "v0.55.2",
    "github.com/cosmos/cosmos-sdk/store/v2": "v2.0.0",
    "github.com/cometbft/cometbft": "v0.40.1",
    "github.com/holiman/uint256": "v1.3.2",
}
ETH = "github.com/ethereum/go-ethereum"
FORK = "github.com/cosmos/go-ethereum"
MAIN = "github.com/xpective/inpinity-pyramid/chain"
FIELDS = ("Path", "Version", "Sum", "GoModSum", "GoVersion")


def observe(raw):
    decoder = json.JSONDecoder()
    modules = {}
    while raw.strip():
        raw = raw.lstrip()
        obj, end = decoder.raw_decode(raw)
        raw = raw[end:]
        if not isinstance(obj, dict) or obj.get("Error"):
            raise ValueError("invalid module record")
        path = obj.get("Path")
        if not isinstance(path, str) or not path or path in modules:
            raise ValueError("invalid or duplicate module path")
        row = {k: obj[k] for k in FIELDS if k in obj}
        if not all(isinstance(v, str) for v in row.values()):
            raise ValueError("invalid module fields")
        if obj.get("Main") is True:
            if path != MAIN or obj.get("Replace") or obj.get("Version"):
                raise ValueError("unexpected main module")
            row["Main"] = True
        elif not row.get("Version"):
            raise ValueError("unversioned dependency")
        if "Replace" in obj:
            rep = obj["Replace"]
            if not isinstance(rep, dict) or not rep.get("Path") or not rep.get("Version") or rep.get("Error"):
                raise ValueError("local or invalid replacement")
            row["Replace"] = {k: rep[k] for k in FIELDS if k in rep}
            if not all(isinstance(v, str) for v in row["Replace"].values()):
                raise ValueError("invalid replacement fields")
        modules[path] = row
    if modules.get(MAIN, {}).get("Main") is not True:
        raise ValueError("missing main module")
    for path, version in CORE.items():
        if modules.get(path, {}).get("Version") != version or modules[path].get("Replace"):
            raise ValueError("core candidate dependency drift: " + path)
    eth = modules.get(ETH, {})
    replacement = eth.get("Replace", {})
    if eth.get("Version") != "v1.17.8" or replacement.get("Path") != FORK or replacement.get("Version") != "v1.17.2-cosmos-0":
        raise ValueError("Ethereum candidate pin drift")
    rows = [modules[path] for path in sorted(modules)]
    encoded = json.dumps(rows, sort_keys=True, separators=(",", ":"), ensure_ascii=True).encode()
    pin = hashlib.sha256(b"inpinity.evm.candidate-module-observation.v1\0" + encoded).hexdigest()
    return {"schema": "inpinity.evm.candidate-module-observation.v1", "modules": rows,
            "sha256": pin, "production_authorized": False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("graph", type=Path)
    parser.add_argument("--expect")
    args = parser.parse_args()
    report = observe(args.graph.read_text())
    print(json.dumps(report, indent=2, sort_keys=True))
    if args.expect is not None and report["sha256"] != args.expect:
        raise SystemExit("candidate graph fingerprint drift")


if __name__ == "__main__":
    main()
