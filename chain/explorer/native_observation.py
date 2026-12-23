"""Validate a narrow local observation. No independent proof verification."""
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
import subprocess
import threading
from math import isqrt
import re
ROOT="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
def inspect(doc,pin,now=None):
    if (doc["Schema"]!="inpinity.local-native-observation.v1" or doc["GenesisSHA256"]!=pin
            or not re.fullmatch(r"inpinity-local-[a-f0-9]{24}",doc["Network"])
            or doc["LocalSingleValidator"] is not True or doc["ProductionAuthorized"] is not False
            or doc["PublicRPCEnabled"] is not False):
        raise ValueError("native observation identity")
    observed=datetime.fromisoformat(doc["ObservedAt"].replace("Z","+00:00"))
    age=((now or datetime.now(timezone.utc))-observed).total_seconds()
    if not -2<=age<=15:raise ValueError("native observation stale")
    p=doc["Point"];a=p["Settlement"];h=p["Height"]
    if (type(h) is not int or not 2<=h<2**53 or a["Height"]!=h or a["Ordinal"]!=h-1
            or p["GenesisRoot"]!=ROOT or p["MonetaryMembershipsVerified"]!=3
            or not all(re.fullmatch(r"[a-f0-9]{64}",p[k]) for k in ("AppHash","BlockHash","FollowingBlockHash","ArchivePin"))):
        raise ValueError("native checkpoint identity")
    keys=("Gross","RegularBurned","ExternalBurned","Net","ActualSupply","RarityHeld","RarityReserve")
    vals={}
    for k in keys:
        v=a[k]
        if not isinstance(v,str) or not re.fullmatch(r"0|[1-9][0-9]{0,77}",v):raise ValueError("native amount")
        vals[k]=int(v)
    if (vals["Gross"]-vals["RegularBurned"]-vals["ExternalBurned"]!=vals["Net"] or vals["Net"]!=vals["ActualSupply"]
            or vals["RarityHeld"]>vals["RarityReserve"] or vals["Gross"]>100_000_000_000*10**18):
        raise ValueError("native accounting")
    ordinal=h-1;row=isqrt(ordinal-1)+1;pos=ordinal-(row-1)**2
    scope="genesis_reference" if ordinal<=1_000_000 else "extension_unverified"
    if (doc["CandidateRow"],doc["CandidatePosition"],doc["GeometryStatus"])!=(row,pos,scope):raise ValueError("native candidate geometry")
    return {"schema":"inpinity.explorer.native-local.v1","network":doc["Network"],"genesis_sha256":pin,
            "observed_at":doc["ObservedAt"],"height":h,"app_hash":p["AppHash"],"ordinal":ordinal,
            "amounts":{k:a[k] for k in keys},"row":row,"position":pos,"geometry_status":scope,
            "reported_memberships":3,"independently_verified":False,"production_authorized":False}


class LocalVerifier:
    """Optional independent process, bound to operator-selected binary and Genesis pins."""
    def __init__(self,binary,binary_pin,genesis_pin):
        self.binary=Path(binary).absolute()
        self.pin=binary_pin
        self.genesis_pin=genesis_pin
        self.genesis=Path.home()/".inpinity-native-local-v1/config/genesis.json"
        if not re.fullmatch(r"[a-f0-9]{64}",binary_pin or "") or not re.fullmatch(r"[a-f0-9]{64}",genesis_pin or ""):
            raise ValueError("explicit verifier and Genesis pins required")
        self.gate=threading.Lock()
        self.previous=None
        self.check_binary()

    def check_binary(self):
        if self.binary.is_symlink() or not self.binary.is_file() or not 0<self.binary.stat().st_size<=512*1024*1024:
            raise ValueError("verifier file")
        with self.binary.open("rb") as f:
            if hashlib.file_digest(f,"sha256").hexdigest()!=self.pin:raise ValueError("verifier binary changed")

    def verify(self,doc,result):
        if not self.gate.acquire(blocking=False):raise ValueError("native verifier busy")
        try:
            self.check_binary()
            raw=json.dumps(doc["Proof"],separators=(",",":")).encode()
            if len(raw)>2*1024*1024:raise ValueError("proof size")
            proc=subprocess.run([str(self.binary),"--native-local",str(self.genesis),self.genesis_pin],
                                input=raw,capture_output=True,timeout=6,check=True)
            if len(proc.stdout)>16384:raise ValueError("verifier response size")
            v=json.loads(proc.stdout)
            p=doc["Point"]
            if (v["Schema"]!="inpinity.local-native-verified.v1" or v["Network"]!=result["network"]
                    or v["GenesisSHA256"]!=self.genesis_pin or v["Height"]!=result["height"]
                    or v["AppHash"]!=result["app_hash"] or v["BlockHash"]!=p["BlockHash"]
                    or v["FollowingBlockHash"]!=p["FollowingBlockHash"] or v["MembershipsVerified"]!=3
                    or v["HeldClaimsVerified"] is not False or v["IndependentOperatorsAuthenticated"] is not False
                    or v["ProductionAuthorized"] is not False):
                raise ValueError("proof and observation identity mismatch")
            keys=set(result["amounts"])-{"RarityHeld"}
            if set(v["Amounts"])!=keys or any(v["Amounts"][k]!=result["amounts"][k] for k in keys):
                raise ValueError("proof and observation amounts differ")
            signed=datetime.fromisoformat(v["FollowingTime"].replace("Z","+00:00"))
            if not -2<=(datetime.now(timezone.utc)-signed).total_seconds()<=30:
                raise ValueError("signed checkpoint is stale")
            if self.previous is not None:
                h,root=self.previous
                if v["Height"]<h or (v["Height"]==h and v["AppHash"]!=root):
                    raise ValueError("checkpoint regression or conflict")
            self.previous=(v["Height"],v["AppHash"])
            return dict(result,independently_verified=True,verified_amount_fields=sorted(keys),
                        held_claims_verified=False,trust_scope="fixed_local_genesis_validator",
                        signed_following_time=v["FollowingTime"])
        finally:self.gate.release()
