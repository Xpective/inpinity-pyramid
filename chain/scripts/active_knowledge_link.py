#!/usr/bin/env python3
"""Bind a private lesson snapshot to verified public history, locally only.

A local association is NOT evidence that learning existed at a historical
height. No private text or snapshot pin is written to the public vault.
"""
import argparse
import json
from pathlib import Path
import secrets
import subprocess

import knowledge_evidence_vault as vault
from knowledge import active_snapshot as snapshot, continuity as c

SCHEMA="inpinity.active-lesson-core.local-link.v1"


def bind(private,expected_snapshot,expected_head,public,expected_vault,expected_policy,window,nonce):
    c.height(window)
    if not c.hash_ok(nonce):
        raise ValueError("private random nonce required")
    checked=snapshot.verify(private,expected_snapshot,expected_head)
    report=vault.verify(public,expected_vault,expected_policy)
    selected=[r for r in report["records"] if r["window_end"]==window]
    if len(selected)!=1:
        raise ValueError("exact admitted window required")
    row=selected[0]
    # The random salt and opening stay local. This is a commitment
    # candidate only; nothing is sent to the chain or public archive.
    body={"schema":SCHEMA,"classification":"private-local-association",
          "nonce":nonce,"snapshot_sha256":checked["snapshot_sha256"],
          "lesson_head":checked["state"]["head"],"lesson_root":checked["state"]["root"],
          "lesson_version":checked["state"]["version"],"vault_sha256":expected_vault,
          "policy_sha256":expected_policy,"network":report["network"],
          "window_end":window,"included_height":row["included_height"],
          "record_sha256":row["record_sha256"],"passport_sha256":row["passport_sha256"],
          "private_snapshot_replay_verified":True,
          "public_history_verified_relative_to_anchor":True,
          "historical_learning_existence_verified":False,"stored_on_chain":False,
          "live_activation":False,"full_ai_state":False}
    return dict(body,link_sha256=c.pin(SCHEMA,body))


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--snapshot",required=True,type=Path)
    parser.add_argument("--expect-snapshot",required=True)
    parser.add_argument("--expect-head",required=True)
    parser.add_argument("--vault",required=True,type=Path)
    parser.add_argument("--expect-vault",required=True)
    parser.add_argument("--expect-policy",required=True)
    parser.add_argument("--window",required=True)
    group=parser.add_mutually_exclusive_group(required=True)
    group.add_argument("--output",type=Path)
    group.add_argument("--verify-link",type=Path)
    args=parser.parse_args()
    try:
        prior=snapshot.read(args.verify_link) if args.verify_link else None
        link=bind(snapshot.read(args.snapshot),args.expect_snapshot,args.expect_head,
                  vault.read(args.vault),args.expect_vault,args.expect_policy,args.window,
                  prior["nonce"] if prior else secrets.token_hex(32))
        if args.output:
            snapshot.write_new(args.output,link)
        elif c.canonical(prior)!=c.canonical(link):
            raise ValueError("local link mismatch")
        print(json.dumps({"link_sha256":link["link_sha256"],"window_end":link["window_end"],
                         "historical_learning_existence_verified":False,
                         "stored_on_chain":False,"live_activation":False},sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,subprocess.SubprocessError) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
