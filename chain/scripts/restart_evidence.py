#!/usr/bin/env python3
"""Read-only continuity evidence around an operator-controlled local restart."""
from __future__ import annotations

import argparse
import json
from pathlib import Path
import re
import sys

import block_evidence as blocks
import local_services as svc

OBSERVATION = "inpinity.restart-observation.v1"
REPORT = "inpinity.restart-report.v1"
BEFORE_COUNT = 100
AFTER_COUNT = 102


def require(condition, message):
    if not condition:
        raise ValueError(message)


def process_fingerprint():
    """Only recognize an existing manager-owned node; never adopt or signal it."""
    record = svc.record("testchain")
    require(record is not None, "No verified managed testchain process")
    pid = record["pid"]
    require(svc.listeners(svc.PORTS["testchain"][0]) == {pid},
            "RPC listener is not the managed testchain process")
    current = svc.identity(pid, "testchain")
    require(svc.same_identity(current, record["identity"], "testchain"),
            "Managed process identity changed")
    # Keep birth time and UID, but do not disclose the raw process command.
    return blocks.digest({"pid": pid, "birth": current.split(maxsplit=6)[:6]})


def node_id(rpc):
    info = rpc("status")["node_info"]
    require(info["network"] == blocks.NETWORK, "Wrong RPC chain ID")
    value = info["id"]
    require(isinstance(value, str) and re.fullmatch(r"[a-fA-F0-9]{40}", value),
            "Invalid CometBFT node ID")
    return value.lower()


def sealed(body):
    return {"body": body, "sha256": blocks.digest(body)}


def unseal(document, schema):
    require(set(document) == {"body", "sha256"}, "Invalid sealed document")
    body = document["body"]
    require(body["schema"] == schema, "Unsupported document schema")
    require(document["sha256"] == blocks.digest(body), "Document digest mismatch")
    return body


def verify_observation(document, phase):
    body = unseal(document, OBSERVATION)
    require(set(body) == {"schema", "phase", "process_fingerprint", "node_id",
                          "evidence"}, "Invalid observation fields")
    require(phase in ("before", "after") and body["phase"] == phase,
            "Unexpected observation phase")
    require(blocks.hash32(body["process_fingerprint"]) == body["process_fingerprint"],
            "Invalid process fingerprint")
    require(isinstance(body["node_id"], str) and
            re.fullmatch(r"[a-f0-9]{40}", body["node_id"]), "Invalid node ID")
    evidence = blocks.verify(body["evidence"])
    count = BEFORE_COUNT if phase == "before" else AFTER_COUNT
    require(len(evidence["records"]) == count, "Unexpected observation block count")
    return body, evidence


def observe(rpc, genesis, process, phase, start=None):
    before_process = process()
    before_node = node_id(rpc)
    count = BEFORE_COUNT if phase == "before" else AFTER_COUNT
    require(phase in ("before", "after"), "Unexpected observation phase")
    if phase == "before":
        require(start is None, "Before observation must use current historical tip")
    else:
        require(type(start) is int, "After observation needs the original start height")
    evidence = blocks.capture(rpc, genesis, start=start, count=count)
    require(node_id(rpc) == before_node and process() == before_process,
            "Node or managed process changed during observation")
    result = sealed({"schema": OBSERVATION, "phase": phase,
                     "process_fingerprint": before_process, "node_id": before_node,
                     "evidence": evidence})
    verify_observation(result, phase)
    return result


def compare(before, after):
    a, ea = verify_observation(before, "before")
    b, eb = verify_observation(after, "after")
    require(a["node_id"] == b["node_id"], "CometBFT node identity differs")
    require(a["process_fingerprint"] != b["process_fingerprint"],
            "Managed process did not change")
    # For a restart of the same home, even the local Genesis bytes must agree.
    require(ea["genesis"] == eb["genesis"], "Genesis evidence differs")
    old, new = ea["records"], eb["records"]
    require(new[:BEFORE_COUNT] == old, "Historical block records changed")
    # blocks.verify already checks every adjacent height and previous hash.
    # Before ended at observed tip minus one; after includes tip and tip+1.
    require(new[-1]["height"] == old[-1]["height"] + 2,
            "No new historical block beyond the original observed tip")
    return sealed({"schema": REPORT, "before": before, "after": after})


def verify_report(document):
    body = unseal(document, REPORT)
    require(set(body) == {"schema", "before", "after"}, "Invalid report fields")
    require(compare(body["before"], body["after"]) == document,
            "Restart report does not match observations")
    return body


def read(path):
    return json.loads(path.read_text(encoding="utf-8"))


def write_new(path, document):
    with path.open("x", encoding="utf-8") as out:
        json.dump(document, out, sort_keys=True, indent=2)
        out.write("\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    before = sub.add_parser("before")
    before.add_argument("--output", type=Path, required=True)
    after = sub.add_parser("after")
    after.add_argument("--before", type=Path, required=True)
    after.add_argument("--output", type=Path, required=True)
    verify = sub.add_parser("verify")
    verify.add_argument("report", type=Path)
    args = parser.parse_args()
    try:
        rpc = blocks.rpc_client(svc.PORTS["testchain"][0])
        genesis = svc.HOME / "config/genesis.json"
        if args.action == "before":
            document = observe(rpc, genesis, process_fingerprint, "before")
            _, evidence = verify_observation(document, "before")
            write_new(args.output, document)
            print("Baseline:", evidence["records"][0]["height"],
                  "to", evidence["records"][-1]["height"])
            print("Observed original tip:", evidence["records"][-1]["height"] + 1)
            print("Required RPC height after restart:", evidence["records"][-1]["height"] + 3)
            print("Baseline SHA256:", document["sha256"])
            return 0
        if args.action == "after":
            baseline = read(args.before)
            _, evidence = verify_observation(baseline, "before")
            # Refuse early rather than silently selecting a different block range.
            require(blocks.status_height(rpc) >= evidence["records"][-1]["height"] + 3,
                    "New historical blocks not yet available; retry after more blocks")
            current = observe(rpc, genesis, process_fingerprint, "after",
                              start=evidence["records"][0]["height"])
            document = compare(baseline, current)
            write_new(args.output, document)
        else:
            document = read(args.report)
        body = verify_report(document)
        old = body["before"]["body"]["evidence"]["evidence"]["records"]
        new = body["after"]["body"]["evidence"]["evidence"]["records"]
        print("PASS: same Genesis bytes, node ID and 100 historical block records")
        print("PASS: changed managed process and extended history:",
              old[-1]["height"], "to", new[-1]["height"])
        print("Restart report SHA256:", document["sha256"])
        print("Local observation only; not snapshot restore or independent replay.")
        return 0
    except (OSError, ValueError, KeyError, TypeError, AttributeError, RuntimeError) as exc:
        print(f"FAIL: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
