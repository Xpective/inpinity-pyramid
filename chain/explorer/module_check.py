"""Read-only inventory of the existing local SDK node and Explorer flags."""
from __future__ import annotations

import argparse
import http.client
import json
import re

HOST = "127.0.0.1"
CHAIN = "inpinity-pyramid-1"
LIMIT = 1024 * 1024
REQUIRED = {"auth", "bank", "staking", "gov", "upgrade", "ibc", "transfer", "pyramid", "chain"}
STUDIO = ("coach", "research", "inbox", "visual")


def get(port, route):
    conn = http.client.HTTPConnection(HOST, port, timeout=10)
    try:
        conn.request("GET", route, headers={"X-Inpinity-AI": "1", "Accept": "application/json"})
        response = conn.getresponse()
        if response.status != 200:
            raise ValueError(f"{route}: HTTP {response.status}")
        raw = response.read(LIMIT + 1)
        if len(raw) > LIMIT:
            raise ValueError(f"{route}: response too large")
        obj = json.loads(raw)
        if not isinstance(obj, dict) or obj.get("error") is not None:
            raise ValueError(f"{route}: invalid response")
        return obj
    finally:
        conn.close()


def review(read=get, require_visual=False, *, require_enabled=True):
    status = read(26657, "/status")["result"]
    if status["node_info"]["network"] != CHAIN:
        raise ValueError("unexpected local chain")
    sync = status["sync_info"]
    height = int(sync["latest_block_height"])
    if height < 1 or sync["catching_up"] is not False:
        raise ValueError("local chain not ready")
    rest = read(1317, "/cosmos/base/tendermint/v1beta1/node_info")["default_node_info"]
    if rest["network"] != CHAIN:
        raise ValueError("unexpected local REST chain")
    rows = read(1317, "/cosmos/upgrade/v1beta1/module_versions")["module_versions"]
    if not isinstance(rows, list) or not 1 <= len(rows) <= 256:
        raise ValueError("invalid module version inventory")
    versions = {}
    for row in rows:
        name, version = row["name"], row["version"]
        if not isinstance(name, str) or not re.fullmatch(r"[a-zA-Z0-9_.-]{1,100}", name) or name in versions:
            raise ValueError("invalid or duplicate module name")
        if type(version) not in (str, int) or not re.fullmatch(r"0|[1-9][0-9]{0,19}", str(version)) or int(version) >= 2**64:
            raise ValueError("invalid module version")
        versions[name] = int(version)
    missing = sorted(REQUIRED - versions.keys())
    if missing:
        raise ValueError("missing SDK version entries: " + ", ".join(missing))
    flags = read(8001, "/api/v1/ai/studio")
    if any(type(flags.get(name)) is not bool for name in STUDIO):
        raise ValueError("invalid Studio flags")
    expected = STUDIO if require_visual else STUDIO[:3]
    if require_enabled and any(not flags[name] for name in expected):
        raise ValueError("requested Studio flags not enabled")
    return {"chain_id": CHAIN, "observed_height": height,
            "sdk_module_versions": dict(sorted(versions.items())),
            "studio_flags": {name: flags[name] for name in STUDIO},
            "scope": "local read-only observations, not proof of module functionality",
            "production_authorized": False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--require-visual", action="store_true")
    args = parser.parse_args()
    try:
        print(json.dumps(review(require_visual=args.require_visual), indent=2, sort_keys=True))
    except (OSError, ValueError, TypeError, KeyError, http.client.HTTPException) as exc:
        parser.exit(1, f"LOCAL MODULE CHECK FAIL: {exc}\n")


if __name__ == "__main__":
    main()
