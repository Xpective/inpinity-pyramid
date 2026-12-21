#!/usr/bin/env python3
"""Redacted, bounded Git snapshot scan. Never opens private node homes or prints matches."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys

REPO=Path(__file__).resolve().parents[2]
LIMIT=4*1024*1024
BASELINE="12dcd8350e5a7b25ddcc02f60fb6151ad5ce6d05"
# Narrow format signatures only: no assertion that unrecognized credentials are safe.
RULES={
    "private_key_pem":re.compile(rb"-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED )?PRIVATE KEY-----"),
    "github_token":re.compile(rb"\b(?:gh[pousr]_[A-Za-z0-9]{36,255}|github_pat_[A-Za-z0-9_]{82,255})\b"),
    "aws_access_id":re.compile(rb"\b(?:AKIA|ASIA)[A-Z0-9]{16}\b"),
    "credential_url":re.compile(rb"(?:https?|postgres(?:ql)?|mysql)://[^/\s:@]{1,128}:[^/\s@]{8,256}@"),
}
KEY_FILES={b"priv_validator_key.json",b"node_key.json",b"id_rsa",b"id_ed25519",b".env",b".env.local"}

def git(repo,*args):
    return subprocess.check_output(["git","-C",str(repo),*args],stderr=subprocess.DEVNULL,timeout=60)

def revision(repo,ref):
    if not isinstance(ref,str) or not re.fullmatch(r"[a-f0-9]{40}|HEAD",ref):raise ValueError("invalid revision")
    return git(repo,"rev-parse","--verify",ref+"^{commit}").decode().strip()

def scan(repo,ref):
    commit=revision(repo,ref)
    rows=git(repo,"ls-tree","-r","-l","-z",commit).split(b"\0")
    hits=set();skips=Counter();scanned=0;total=0
    for row in filter(None,rows):
        meta,path=row.split(b"\t",1)
        mode,kind,oid,size=meta.split()
        if path.rsplit(b"/",1)[-1] in KEY_FILES:
            hits.add((path,"sensitive_filename",oid))
        if kind!=b"blob":
            skips["non_blob"]+=1;continue
        n=int(size)
        if n>LIMIT:
            skips["oversized_blob"]+=1;continue
        total+=n
        if total>512*1024*1024:raise ValueError("scan budget exceeded")
        raw=git(repo,"cat-file","blob",oid.decode())
        if len(raw)!=n:raise ValueError("blob size mismatch")
        scanned+=1
        for name,pattern in RULES.items():
            for match in pattern.finditer(raw):
                # Internal comparison only; never export credential hashes or paths.
                value=raw if name=="private_key_pem" else match.group()
                hits.add((path,name,hashlib.sha256(value).digest()))
    return commit,hits,{"scanned_blobs":scanned,"scanned_bytes":total,"skipped":dict(skips)}

def report(repo=REPO,ref="HEAD",baseline=None):
    commit,hits,stats=scan(repo,ref)
    old=set();old_commit=None
    if baseline:old_commit,old,_=scan(repo,baseline)
    new=hits-old
    return {"schema":"inpinity.secret-guard.v1","commit":commit,"baseline":old_commit,**stats,
            "finding_counts":dict(Counter(h[1] for h in hits)),
            "new_finding_counts":dict(Counter(h[1] for h in new)) if baseline else None,
            "new_findings":len(new) if baseline else None,"history_scanned":False,
            "worktree_scanned":False,"credentials_printed":False,"comprehensive":False}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--baseline");p.add_argument("--fail-new",action="store_true")
    a=p.parse_args()
    try:
        if a.fail_new and not a.baseline:raise ValueError("baseline required")
        out=report(baseline=a.baseline)
        print(json.dumps(out,indent=2,sort_keys=True))
        return 1 if a.fail_new and out["new_findings"] else 0
    except (OSError,ValueError,subprocess.SubprocessError):
        print('{"status":"SCAN_FAILED","credentials_printed":false}',file=sys.stderr)
        return 2
if __name__=="__main__":sys.exit(main())
