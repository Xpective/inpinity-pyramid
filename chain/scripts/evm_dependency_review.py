"""Compare exact direct requirements and replacements, not a resolved build graph."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

CORE = ("github.com/cosmos/cosmos-sdk", "github.com/cosmos/cosmos-sdk/store/v2",
        "github.com/cometbft/cometbft", "github.com/holiman/uint256")
ETH = "github.com/ethereum/go-ethereum"

def read(path):
    path = Path(path).resolve()
    raw = path.read_bytes()
    obj = json.loads(subprocess.check_output(["go", "mod", "edit", "-json", str(path)], cwd=path.parent))
    req = {x["Path"]: x["Version"] for x in obj.get("Require") or []}
    replacements = obj.get("Replace") or []
    return {"go": obj["Go"], "sha256": hashlib.sha256(raw).hexdigest(),
            "requirements": req, "replacements": replacements}

def compare(native, reference):
    a, b = native["requirements"], reference["requirements"]
    def effective(doc, name):
        version = doc["requirements"].get(name)
        matches = [r for r in doc["replacements"] if r["Old"]["Path"] == name
                   and r["Old"].get("Version") in (None, "", version)]
        if len(matches) > 1:
            raise ValueError("ambiguous replacement: " + name)
        return matches[0]["New"] if matches else {"Path": name, "Version": version}
    core = {name: {"native": effective(native, name), "reference": effective(reference, name)}
            for name in CORE}
    if not all(name in a and name in b and v["native"] == v["reference"] for name, v in core.items()):
        raise ValueError("core dependency drift")
    ethereum = {"native": effective(native, ETH), "reference": effective(reference, ETH)}
    return {"schema": "inpinity.evm.dependency-review.v1", "native": native, "reference": reference,
            "core": core, "ethereum": ethereum,
            "go_toolchain_differs": native["go"] != reference["go"],
            "ethereum_differs": ethereum["native"] != ethereum["reference"],
            "shared_requirement_differences": {k: [a[k], b[k]] for k in sorted(a.keys() & b.keys()) if a[k] != b[k]},
            "reference_only_requirements": sorted(b.keys() - a.keys()),
            "native_only_requirements": sorted(a.keys() - b.keys()),
            "resolved_graph_verified": False, "native_runtime_compiled": False,
            "production_authorized": False}

if __name__ == "__main__":
    print(json.dumps(compare(read(sys.argv[1]), read(sys.argv[2])), indent=2, sort_keys=True))
