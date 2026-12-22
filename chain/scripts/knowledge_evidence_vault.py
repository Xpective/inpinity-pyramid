#!/usr/bin/env python3
"""Portable public knowledge evidence, offline verification and extraction.

Bounded V1 full prefix, not a backup of private AI state or validator keys.
The expected vault and policy pins must be retained independently.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

import knowledge_observation_store as journal
from block_evidence import require, number
from native_migration_inventory import unique
from knowledge import continuity as c, continuity_pages as pages
import recovery_checkpoint as cp

SCHEMA="inpinity.knowledge-evidence-vault.v1"
MAX_BYTES=192*1024*1024
MAX_OBJECTS=256
MAX_ROWS=64


def selected_objects(archive,tail,journal_root,journal_tail):
    """Only copy objects reachable from the two explicitly selected tails."""
    result={"pages":{},"content":{},"journal":{}}
    count=0
    pin=tail
    while pin:
        require(pin not in result["pages"] and len(result["pages"])<MAX_ROWS,"vault page budget")
        p=pages.page(archive,pin);result["pages"][pin]=p
        for row in p["passports"]:
            count+=1
            require(count<=MAX_ROWS,"vault row budget")
            h=row["content_sha256"]
            if h not in result["content"]:
                result["content"][h]=pages.read(archive,"content",h)
        pin=p["previous_page_sha256"]
    pin=journal_tail
    while pin:
        require(pin not in result["journal"] and len(result["journal"])<journal.MAX_SEGMENTS,"vault journal budget")
        body,_=journal.read(journal_root,pin)
        result["journal"][pin]=body
        pin=body["previous_sha256"]
    return result


def make(archive,tail,journal_root,journal_tail,policy,transactions):
    require(c.hash_ok(tail) and c.hash_ok(journal_tail),"selected tails required")
    objects=selected_objects(archive,tail,journal_root,journal_tail)
    body={"schema":SCHEMA,"policy":policy,"policy_sha256":journal.check_policy(policy),
          "archive_tail":tail,"journal_tail":journal_tail,"objects":objects,"transactions":transactions}
    require(len(cp.canonical(body))<=MAX_BYTES,"vault byte budget")
    return body


def pin(body):
    return c.pin(SCHEMA,body)


def unpack(root,body):
    """Publish only fixed content-addressed paths in a fresh directory."""
    root=Path(root)
    root.mkdir(mode=0o700,parents=False,exist_ok=False)
    objects=body["objects"]
    require(isinstance(objects,dict) and set(objects)=={"pages","content","journal"} and
            all(isinstance(v,dict) and 1<=len(v)<=MAX_OBJECTS for v in objects.values()) and
            sum(map(len,objects.values()))<=MAX_OBJECTS,"vault object budget")
    for kind in ("pages","content"):
        for digest,obj in objects[kind].items():
            pages.publish_object(root/"archive",kind,digest,obj)
    for digest,obj in objects["journal"].items():
        require(c.hash_ok(digest) and c.pin(journal.SEGMENT,obj)==digest,"journal object digest")
        actual,_=journal.publish(root/"journal",obj)
        require(actual==digest,"journal object publication")
    (root/"policy.json").write_bytes(cp.canonical(body["policy"]))
    (root/"transactions.json").write_bytes(cp.canonical(body["transactions"]))


def verify_tx(e,successor,record,witness,policy):
    # Reconstruct the expected message from the verified state record,
    # never accept caller-supplied message fields as the source of truth.
    require(isinstance(e,dict) and set(e)=={"Headers","Tx"},"transaction evidence envelope")
    request=dict(e,Authority=policy["authority"],Window=record["WindowEnd"],
                 Previous=record["PreviousRecordSHA256"],Index=record["IndexSHA256"],Witness=witness)
    raw=cp.canonical(request)
    require(len(raw)<=cp.MAX_EVIDENCE,"transaction evidence budget")
    result=subprocess.run(["go","run","-mod=readonly","./cmd/checkpointverify","--knowledge-tx",successor],
                          cwd=cp.CHAIN,input=raw,stdout=subprocess.PIPE,check=True,timeout=120)
    report=json.loads(result.stdout,object_pairs_hook=unique)
    require(report["schema"]=="inpinity.knowledge-tx-receipt.study.v1" and report["network"]==policy["network"]
            and report["height"]==record["IncludedHeight"] and report["following_block"]==successor
            and report["authority"]==policy["authority"] and report["window"]==record["WindowEnd"]
            and report["previous"]==record["PreviousRecordSHA256"] and report["index"]==record["IndexSHA256"]
            and report["witness_sha256"]==hashlib.sha256(cp.canonical(witness)).hexdigest()
            and report["code"]==0 and report["exact_message_verified"] is True
            and report["inclusion_and_code_verified_relative_to_anchor"] is True
            and report["independent_signature_replay"] is False and report["paid_fee_verified"] is False
            and report["independent_chain_trust"] is False,"transaction receipt mismatch")
    return report


def verify(body,expected,expected_policy,*,destination=None):
    require(isinstance(body,dict) and set(body)=={"schema","policy","policy_sha256","archive_tail",
            "journal_tail","objects","transactions"} and body["schema"]==SCHEMA and
            c.hash_ok(expected) and c.hash_ok(expected_policy) and len(cp.canonical(body))<=MAX_BYTES
            and pin(body)==expected,"vault envelope or external pin")
    p=body["policy"]
    require(journal.check_policy(p)==body["policy_sha256"]==expected_policy,"vault policy mismatch")
    with tempfile.TemporaryDirectory(prefix="inpinity-evidence-verify-") as tmp:
        root=Path(tmp)/"restored"
        unpack(root,body)
        archive=root/"archive";jr=root/"journal"
        tail=body["archive_tail"];jt=body["journal_tail"]
        require(selected_objects(archive,tail,jr,jt)==body["objects"],"unreferenced or missing vault objects")
        state=journal.verify(jr,p,jt)
        full=pages.verify(archive,tail,scan_limit=MAX_ROWS)
        require(full["passports"]<=MAX_ROWS,"vault passport count")
        # Follow the entire selected archive and journal in historical order.
        page_pin=tail;rows=[]
        while page_pin:
            page=pages.page(archive,page_pin)
            rows.extend((r,page_pin) for r in reversed(page["passports"]))
            page_pin=page["previous_page_sha256"]
        rows.reverse()
        segments=[];jp=jt
        while jp:
            segment,_=journal.read(jr,jp);segments.append(segment);jp=segment["previous_sha256"]
        segments.reverse()
        require(segments[0]["report"]["record"] is None and
                segments[0]["report"]["checkpoint_prefix_empty_verified_relative_to_anchor"] is True,
                "vault requires initial proven empty namespace")
        # The journal has already replayed the evidence at each endpoint.
        # Require the actual inclusion successor for EVERY new record,
        # not just a later observation, and no skipped committed records.
        admissions=[]
        previous=None
        for segment in segments:
            report=segment["report"];record=report["record"]
            if record==previous:
                continue
            require(record is not None and report["nonempty_head_verified_relative_to_anchor"] is True
                    and report["state_height"]==str(record["IncludedHeight"])
                    and segment["through_height"]==record["IncludedHeight"]+1
                    and record["PreviousWindow"]==(previous["WindowEnd"] if previous else 0)
                    and record["PreviousRecordSHA256"]==(previous["RecordSHA256"] if previous else ""),
                    "missing exact inclusion or predecessor evidence")
            witness=segment["evidence"][0]["witness"]
            require(witness==segment["evidence"][1]["witness"],"admission witness disagreement")
            admissions.append((record,witness,report))
            previous=record
        transactions=body["transactions"]
        require(isinstance(transactions,dict) and len(rows)==len(admissions)==len(transactions)>0
                and set(transactions)=={r["window_end"] for r,_ in rows},"vault coverage mismatch")
        reviews=[]
        for (passport,page_pin),(record,witness,report) in zip(rows,admissions):
            window=passport["window_end"]
            require(record["WindowEnd"]==c.height(window) and passport["chain_id"]==p["network"]
                    and passport["genesis_root"]==p["genesis"] and record["PassportSHA256"]==passport["passport_sha256"]
                    and record["ContentSHA256"]==passport["content_sha256"] and record["PageSHA256"]==page_pin
                    and record["MissingWindows"]==number(passport["missing_windows_before"]),
                    "archive and committed record mismatch")
            tx=verify_tx(transactions[window],report["last_block"],record,witness,p)
            require(tx["app_hash"]==report["app_hash"],"transaction and state root mismatch")
            reviews.append({"window_end":window,"included_height":record["IncludedHeight"],
                            "passport_sha256":record["PassportSHA256"],"content_sha256":record["ContentSHA256"],
                            "record_sha256":record["RecordSHA256"],"index_sha256":record["IndexSHA256"],
                            "tx_hash":tx["tx_hash"],"successor":report["last_block"],"app_hash":report["app_hash"],
                            "change":passport["change"],"missing_windows_before":passport["missing_windows_before"]})
        require(previous==state["report"]["record"],"final head mismatch")
        review={"schema":"inpinity.knowledge-evidence-vault.review.v1","vault_sha256":expected,
                "policy_sha256":expected_policy,"network":p["network"],"archive_tail":tail,"journal_tail":jt,
                "verified_through_height":str(state["height"]),"records":reviews,"semantic_replay_verified":True,
                "complete_selected_checkpoint_lineage_verified_relative_to_anchor":True,
                "exact_successful_transactions_verified_relative_to_anchor":True,
                "current_freshness_verified":False,"independent_chain_trust":False,
                "active_knowledge":False,"production_authorized":False}
        if destination is not None:
            dest=Path(destination)
            dest.mkdir(mode=0o700,parents=False,exist_ok=False)
            try:
                for item in root.iterdir():
                    if item.is_dir():
                        shutil.copytree(item,dest/item.name)
                    else:
                        shutil.copyfile(item,dest/item.name)
                (dest/"review.json").write_bytes(cp.canonical(review))
            except BaseException:
                shutil.rmtree(dest)
                raise
        return review


def read(path):
    require(path.is_file() and not path.is_symlink(),"vault input file")
    raw=cp.read(path,MAX_BYTES)
    body=json.loads(raw,object_pairs_hook=unique)
    require(cp.canonical(body)==raw,"noncanonical vault")
    return body


def write_new(path,body):
    raw=cp.canonical(body)
    require(len(raw)<=MAX_BYTES,"vault byte budget")
    with tempfile.NamedTemporaryFile(dir=path.parent) as tmp:
        tmp.write(raw);tmp.flush();os.fsync(tmp.fileno())
        os.link(tmp.name,path)
    fd=os.open(path.parent,os.O_RDONLY)
    try:os.fsync(fd)
    finally:os.close(fd)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest="action",required=True)
    b=sub.add_parser("build")
    b.add_argument("--archive",required=True,type=Path);b.add_argument("--tail",required=True)
    b.add_argument("--journal",required=True,type=Path);b.add_argument("--journal-tail",required=True)
    b.add_argument("--policy",required=True,type=Path);b.add_argument("--transactions",required=True,type=Path)
    b.add_argument("--expect-policy",required=True);b.add_argument("--output",required=True,type=Path)
    for name in ("verify","restore"):
        a=sub.add_parser(name);a.add_argument("--file",required=True,type=Path)
        a.add_argument("--expect",required=True);a.add_argument("--expect-policy",required=True)
        if name=="restore":a.add_argument("--destination",required=True,type=Path)
    args=parser.parse_args()
    try:
        if args.action=="build":
            p=journal.load(args.policy,65536)
            require(journal.check_policy(p)==args.expect_policy,"external policy pin")
            body=make(args.archive,args.tail,args.journal,args.journal_tail,p,
                      journal.load(args.transactions,MAX_BYTES))
            result=verify(body,pin(body),args.expect_policy)
            write_new(args.output,body)
        else:
            body=read(args.file)
            result=verify(body,args.expect,args.expect_policy,destination=getattr(args,"destination",None))
        print(json.dumps(result,indent=2,sort_keys=True))
    except (ValueError,TypeError,KeyError,OSError,subprocess.SubprocessError) as exc:
        parser.error(str(exc))


if __name__=="__main__":
    main()
