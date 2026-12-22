#!/usr/bin/env python3
"""Real block transaction receipts relative to an externally retained checkpoint.
Does NOT establish paid fees, signer identity, or independently trusted chain."""
import argparse
import base64
import hashlib
import json
from pathlib import Path
import recovery_checkpoint as cp
from block_evidence import require,digest,number
from native_migration_inventory import unique

def report(bundle,evidence,raw,pin):
    verified=cp.verify(bundle,evidence,raw,pin)["body"]
    doc=json.loads(raw,object_pairs_hook=unique)
    rows=[]
    for block in doc["blocks"]:
        for index,(encoded,code) in enumerate(zip(block["txs"],block["codes"])):
            tx=base64.b64decode(encoded,validate=True)
            rows.append({"height":block["height"],"block_hash":block["block"],"data_hash":block["data_hash"],
                         "tx_index":index,"tx_hash":hashlib.sha256(tx).hexdigest(),"code":number(code),
                         "execution_succeeded":number(code)==0})
            require(len(rows)<=100000,"receipt budget")
    body={"schema":"inpinity.authentic-block-receipts.study.v1","network":doc["network"],
          "genesis_root":verified["genesis_root"],"checkpoint_sha256":pin,
          "first_height":doc["blocks"][0]["height"],"last_height":doc["blocks"][-1]["height"],
          "transactions":rows,"transaction_bytes_and_codes_verified_relative_to_checkpoint":True,
          "independent_chain_trust":False,"fee_payer_authenticated":False,"paid_fee_verified":False,
          "rarity_admission_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

def capture(directory,pin):
    bundle=json.loads(cp.read(directory/"checkpoint.json",65536),object_pairs_hook=unique)
    evidence=json.loads(cp.read(directory/"headers.json",cp.MAX_EVIDENCE),object_pairs_hook=unique)
    raw=cp.read(directory/"isbp.json",64*1024*1024)
    return report(bundle,evidence,raw,pin)

def exercise(bundle,evidence,raw):
    pin=bundle["checkpoint_sha256"]
    out=report(bundle,evidence,raw,pin)
    rows=out["body"]["transactions"]
    require(len(rows)==20 and [x["code"] for x in rows]==[0,5]*10,"unexpected signed receipt fixture")
    require(len({x["tx_hash"] for x in rows})==20,"duplicate fixture transaction")
    return {"transactions":len(rows),"successful":sum(x["execution_succeeded"] for x in rows),
            "failed":sum(not x["execution_succeeded"] for x in rows),"report_sha256":out["report_sha256"],
            "paid_fee_verified":False,"rarity_admission_authorized":False}

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--directory",type=Path,required=True)
    p.add_argument("--expect",required=True)
    a=p.parse_args();print(json.dumps(capture(a.directory,a.expect),indent=2,sort_keys=True))
