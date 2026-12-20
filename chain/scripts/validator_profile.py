#!/usr/bin/env python3
"""Read-only, height-pinned local SDK and CometBFT validator profile."""
import argparse
import base64
import hashlib
from http.client import HTTPConnection, HTTPException
import json
from pathlib import Path
import re
import sys
from urllib.parse import urlencode

import block_evidence as blocks
from block_evidence import require
import validator_window as window

POWER_UNIT = 1_000_000  # Cosmos SDK v0.55.2 DefaultPowerReduction
STAKING = "/cosmos/staking/v1beta1"
DISTRIBUTION = "/cosmos/distribution/v1beta1/validators/"
SCHEMA = "inpinity.validator-profile.v1"


def sdk_get(path, height):
    conn = HTTPConnection("127.0.0.1", 1317, timeout=10)
    try:
        conn.request("GET", path, headers={"x-cosmos-block-height": str(height)})
        response = conn.getresponse()
        require(response.status == 200, f"SDK HTTP {response.status} at {path}")
        require(response.getheader("x-cosmos-block-height") == str(height),
                f"SDK did not confirm height {height} at {path}")
        data = response.read(blocks.MAX_RESPONSE + 1)
        require(len(data) <= blocks.MAX_RESPONSE, "Oversized SDK response")
        return json.loads(data)
    finally:
        conn.close()


def integer(value):
    require(isinstance(value, str) and re.fullmatch(r"0|[1-9][0-9]{0,77}", value),
            "Invalid SDK integer")
    return int(value)


def atomic(value):
    require(isinstance(value, str) and re.fullmatch(r"(0|[1-9][0-9]{0,77})(\.[0-9]{1,18})?", value),
            "Invalid decimal coin")
    whole, _, digits = value.partition(".")
    return int(whole + digits.ljust(18, "0"))


def decimal(n):
    return f"{n // 10**18}.{n % 10**18:018d}"


def coins(items):
    result = {}
    require(items is None or isinstance(items, list), "Invalid coin list")
    for item in items or []:
        denom = item["denom"]
        require(isinstance(denom, str) and denom and denom not in result, "Invalid or duplicate denom")
        result[denom] = atomic(item["amount"])
    return result


def rewards(read, operator):
    prefix = DISTRIBUTION + operator
    gross = coins(read(prefix + "/outstanding_rewards")["rewards"]["rewards"])
    fees = coins(read(prefix + "/commission")["commission"]["commission"])
    result = {}
    for denom in sorted(gross.keys() | fees.keys()):
        total, fee = gross.get(denom, 0), fees.get(denom, 0)
        require(fee <= total, "Commission exceeds outstanding rewards")
        result[denom] = {"outstanding": decimal(total), "commission_included": decimal(fee),
                         "remaining": decimal(total - fee)}
    return result


def paged(read, path, key, **params):
    for page in range(10):
        query = urlencode(dict(params, **{"pagination.limit": 100, "pagination.offset": page*100}))
        data = read(path + "?" + query)
        rows = data[key]
        require(isinstance(rows, list) and len(rows) <= 100, "Invalid SDK page")
        yield from rows
        if not data["pagination"]["next_key"]:
            return
        require(len(rows) == 100, "Incomplete SDK page")
    raise ValueError("SDK result exceeds 1000 entries")


def split_stake(read, validator, denom, tokens):
    op = validator["operator_address"]
    seen = set()
    own = external = shares = 0
    for row in paged(read, STAKING + "/validators/" + op + "/delegations", "delegation_responses"):
        entry, coin = row["delegation"], row["balance"]
        account = entry["delegator_address"]
        require(entry["validator_address"] == op and coin["denom"] == denom and account not in seen
                and re.fullmatch("inpi1[a-z0-9]{38}", account), "Invalid delegation")
        seen.add(account)
        shares += atomic(entry["shares"])
        # Compare the 20-byte Bech32 payload, excluding HRP and six checksum symbols.
        if account[5:-6] == op[12:-6]:
            own += integer(coin["amount"])
        else:
            external += integer(coin["amount"])
    require(shares == atomic(validator["delegator_shares"]), "Incomplete delegation shares")
    dust = tokens - own - external
    require(0 <= dust < len(seen), "Delegated tokens do not reconcile")
    return {"self_units": str(own), "external_units": str(external), "rounding_units": str(dust)}


def reconcile(read, powers):
    denom = read(STAKING + "/params")["params"]["bond_denom"]
    require(isinstance(denom, str) and denom, "Missing bond denomination")
    pool = read(STAKING + "/pool")["pool"]
    bonded, unbonded = integer(pool["bonded_tokens"]), integer(pool["not_bonded_tokens"])
    supply = read("/cosmos/bank/v1beta1/supply/by_denom?" + urlencode({"denom": denom}))["amount"]
    require(supply["denom"] == denom and integer(supply["amount"]) >= bonded + unbonded,
            "Bank supply below staking pools")
    result, operators, total = {}, set(), 0
    for v in paged(read, STAKING + "/validators", "validators", status="BOND_STATUS_BONDED"):
        op, pub = v["operator_address"], v["consensus_pubkey"]
        require(re.fullmatch("inpivaloper1[a-z0-9]{38}", op) and op not in operators
                and v["status"] == "BOND_STATUS_BONDED" and v["jailed"] is False,
                "Invalid bonded validator")
        operators.add(op)
        raw = base64.b64decode(pub["key"], validate=True)
        require(pub["@type"] == "/cosmos.crypto.ed25519.PubKey" and len(raw) == 32,
                "Expected Ed25519 consensus key")
        key = hashlib.sha256(raw).digest()[:20].hex().upper()
        tokens = integer(v["tokens"])
        require(key not in result and key in powers and tokens // POWER_UNIT == powers[key],
                f"SDK/Comet power mismatch for {key}")
        total += tokens
        result[key] = {"operator": op, "power": str(powers[key]), "bonded_units": str(tokens),
                       **split_stake(read, v, denom, tokens), "rewards": rewards(read, op)}
    require(result.keys() == powers.keys() and total == bonded, "Incomplete bonded set or pool mismatch")
    return {"denom": denom, "supply_units": supply["amount"], "bonded_units": str(bonded),
            "not_bonded_units": str(unbonded), "validators": result}


def profile(rpc, genesis, sdk=sdk_get, start=None):
    identity = window.node_id(rpc)
    history = window.observe(rpc, genesis, start)
    end = history["heights"][-1]
    require(end > 2, "Window too early")
    powers = window.members(rpc, end)
    require(window.summarize(powers) == history["last_set"], "Set changed during read")
    data = reconcile(lambda path: sdk(path, end-2), powers)
    require(window.node_id(rpc) == identity and blocks.status_height(rpc) > end, "RPC changed")
    return {"schema": SCHEMA, "network": blocks.NETWORK, "sdk_height": end-2,
            "comet_height": end, "window": history, **data}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--genesis", type=Path, required=True)
    parser.add_argument("--start", type=int)
    parser.add_argument("--output", type=Path)
    args = parser.parse_args()
    try:
        result = profile(blocks.rpc_client(26657), args.genesis, start=args.start)
        text = json.dumps(result, indent=2, sort_keys=True)
        if args.output:
            with args.output.open("x", encoding="utf-8") as file:
                file.write(text + "\n")
        print(text)
    except (OSError, HTTPException, ValueError, TypeError, KeyError, AttributeError) as exc:
        print("FAIL:", exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
