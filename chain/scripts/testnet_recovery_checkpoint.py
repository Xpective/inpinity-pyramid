"""Detached operator-signed recovery checkpoints for the fixed four-node review.
Keep the receipt and its pin outside the validator host. No private-key
loading, signer restore, startup permission or consensus-key signature.
"""
import argparse,json,re,subprocess
from pathlib import Path
from block_evidence import digest,require
import native_genesis_candidate as candidate
import testnet_operator_review as operator
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from cryptography.exceptions import InvalidSignature

DOMAIN=b"inpinity.testnet.recovery-checkpoint.v1\x00"
ZERO="0"*64

def audit_scope(w,b,row):
    require(type(w) is dict and set(w)=={"Schema","GenesisSHA256","ValidatorAddress","StateSHA256","Height","Round","Step","ProductionAuthorized"},"signer audit fields")
    require(w["Schema"]=="inpinity.validator-signer-watermark.v1" and w["GenesisSHA256"]==b["genesis_sha256"]
            and w["ValidatorAddress"]==row["validator_address"].lower() and candidate.pin(w["StateSHA256"]) and w["ProductionAuthorized"] is False,"signer audit identity")
    h,r,s=(w[k] for k in ("Height","Round","Step"))
    require(type(h) is int and 0<=h<2**63 and type(r) is int and 0<=r<2**31 and type(s) is int and 0<=s<=3
            and ((h==0 and r==0 and s==0) or (h>0 and s>0)),"signer audit HRS")
    return h,r,s

def verify_floor(current,prior,b,row):
    now=audit_scope(current,b,row);old=audit_scope(prior,b,row)
    require(now>=old and (now!=old or current["StateSHA256"]==prior["StateSHA256"]),"signer rollback or same-HRS conflict")

def verify_proof(genesis,proof,b,verifier,verifier_pin):
    require(candidate.pin(verifier_pin) and candidate.sha(candidate.read(genesis,64*1024*1024))==b["genesis_sha256"],"Genesis or verifier pin")
    require(candidate.binary_hash(verifier)[0]==verifier_pin and not verifier.is_symlink(),"verifier bytes")
    raw=operator.canonical(proof)
    require(len(raw)<=2*1024*1024,"proof size")
    result=subprocess.run([str(verifier.resolve()),"--native-four",str(genesis),b["genesis_sha256"]],input=raw,capture_output=True,timeout=20,check=True)
    require(len(result.stdout)<=16384 and candidate.binary_hash(verifier)[0]==verifier_pin,"verifier output or changed binary")
    v=json.loads(result.stdout,object_pairs_hook=candidate.release.unique)
    require(v["Schema"]=="inpinity.four-native-verified.v1" and v["Network"]==b["chain_id"] and v["GenesisSHA256"]==b["genesis_sha256"]
            and v["MembershipsVerified"]==3 and all(v[k] is False for k in ("ProductionAuthorized","IndependentOperatorsAuthenticated","HeldClaimsVerified")),"proof scope")
    require(type(v["Height"]) is int and 2<=v["Height"]<2**63-1 and all(candidate.pin(v[k]) for k in ("BlockHash","FollowingBlockHash","AppHash")),"proof checkpoint")
    return v

def statement(manifest,mp,rows,rp,attestations,addr,audit,verified,proof_pin,verifier_pin,previous=None,previous_pin=ZERO):
    b=candidate.validate_manifest(manifest,mp)
    reg=operator.roster(manifest,mp,rows)
    operator.verify(manifest,mp,rows,rp,attestations)
    row=next((x for x in reg["operators"] if x["validator_address"]==addr),None)
    require(row is not None and candidate.pin(proof_pin) and candidate.pin(verifier_pin),"recovery operator or proof pin")
    hrs=audit_scope(audit,b,row)
    require(verified["Schema"]=="inpinity.four-native-verified.v1" and verified["GenesisSHA256"]==b["genesis_sha256"]
            and verified["Network"]==b["chain_id"] and verified["MembershipsVerified"]==3 and verified["ProductionAuthorized"] is False
            and type(verified["Height"]) is int and 2<=verified["Height"]<2**63-1 and hrs[0]>=verified["Height"]
            and all(candidate.pin(verified[k]) for k in ("BlockHash","FollowingBlockHash","AppHash")),"recovery checkpoint scope")
    seq=1
    if previous is None:require(previous_pin==ZERO,"initial recovery pin")
    else:
        old=check_receipt(previous,previous_pin,mp,rp,row)
        verify_floor(audit,old["signer_audit"],b,row)
        require(verified["Height"]>=old["checkpoint"]["Height"],"checkpoint height rollback")
        if verified["Height"]==old["checkpoint"]["Height"]:
            require(all(verified[k]==old["checkpoint"][k] for k in ("BlockHash","FollowingBlockHash","AppHash")),"same-height checkpoint conflict")
        seq=old["sequence"]+1
    return {"schema":"inpinity.testnet.recovery-statement.v1","manifest_sha256":mp,"roster_sha256":rp,
            "operator":row,"sequence":seq,"previous_receipt_sha256":previous_pin,"signer_audit":audit,
            "checkpoint":{k:verified[k] for k in ("Height","BlockHash","FollowingBlockHash","AppHash")},
            "proof_sha256":proof_pin,"verifier_sha256":verifier_pin,"production_authorized":False}

def check_receipt(receipt,pin,mp,rp,row):
    require(type(receipt) is dict and set(receipt)=={"statement","signature"} and candidate.pin(pin) and digest(receipt)==pin,"externally retained receipt pin")
    s=receipt["statement"]
    require(s["schema"]=="inpinity.testnet.recovery-statement.v1" and s["manifest_sha256"]==mp and s["roster_sha256"]==rp
            and s["operator"]==row and s["production_authorized"] is False and type(s["sequence"]) is int and 1<=s["sequence"]<2**63
            and candidate.pin(s["previous_receipt_sha256"]) and candidate.pin(s["proof_sha256"]) and candidate.pin(s["verifier_sha256"]),"recovery receipt scope")
    sig=receipt["signature"]
    require(type(sig) is str and re.fullmatch(r"[a-f0-9]{128}",sig),"recovery signature")
    try:Ed25519PublicKey.from_public_bytes(bytes.fromhex(row["review_key"])).verify(bytes.fromhex(sig),DOMAIN+operator.canonical(s))
    except InvalidSignature as exc:raise ValueError("invalid recovery review signature") from exc
    return s

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("manifest","roster","attestations","audit","genesis","proof","verifier"):p.add_argument("--"+n,type=Path,required=True)
    for n in ("manifest-pin","roster-pin","validator-address","verifier-pin"):p.add_argument("--"+n,required=True)
    p.add_argument("--previous",type=Path);p.add_argument("--previous-pin",default=ZERO);p.add_argument("--receipt",type=Path);p.add_argument("--receipt-pin")
    a=p.parse_args()
    def load(f):return json.loads(candidate.read(f,4*1024*1024),object_pairs_hook=candidate.release.unique)
    manifest=load(a.manifest);b=candidate.validate_manifest(manifest,a.manifest_pin)
    proof=load(a.proof);v=verify_proof(a.genesis,proof,b,a.verifier,a.verifier_pin)
    s=statement(manifest,a.manifest_pin,load(a.roster),a.roster_pin,load(a.attestations),a.validator_address,load(a.audit),v,digest(proof),a.verifier_pin,
                None if a.previous is None else load(a.previous),a.previous_pin)
    out={"statement":s,"statement_sha256":digest(s),"signature_domain_hex":DOMAIN.hex(),
         "external_signer_required":True,"startup_authorized":False}
    if a.receipt is not None:
        receipt=load(a.receipt);require(check_receipt(receipt,a.receipt_pin,a.manifest_pin,a.roster_pin,s["operator"])==s,"signed statement differs")
        out.update(receipt_sha256=a.receipt_pin,review_signature_verified=True)
    else:require(a.receipt_pin is None,"receipt pin without receipt")
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":main()
