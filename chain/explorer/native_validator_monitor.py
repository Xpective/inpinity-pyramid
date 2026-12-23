"""Fixed-home validator observations. No private-key access or remote RPC.
Local files are untrusted observations, not cryptographic network proofs.
"""
import json,re,stat,time,hashlib,subprocess,threading
from pathlib import Path
from datetime import datetime
ROOT="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
def matches(v,n):return isinstance(v,str) and re.fullmatch("[a-f0-9]{%d}"%n,v) is not None
def check(v):
    if not v:raise ValueError("invalid validator observation")
def read(path,limit):
    check(stat.S_ISREG(path.lstat().st_mode))
    with path.open("rb") as f:raw=f.read(limit+1)
    check(0<len(raw)<=limit)
    return json.loads(raw)
def observation(root,slot,now,verifier=None):
    path=root/(".inpinity-native-validator-v1-%d"%slot)
    try:
        info=path.lstat();check(stat.S_ISDIR(info.st_mode) and stat.S_IMODE(info.st_mode)==0o700)
        b=read(path/"binding.json",8192);o=read(path/"observation.json",2*1024*1024);i=b["Identity"]
        check(b["Schema"]=="inpinity.local-validator-binding.v1" and i["Schema"]=="inpinity.local-validator-identity.v1"
              and i["Slot"]==slot==o["Slot"] and o["Schema"]=="inpinity.local-validator-observation.v1")
        check(re.fullmatch(r"inpinity-testnet-review-[a-f0-9]{12}",b["Network"]) and o["Network"]==b["Network"])
        for k in ("GenesisSHA256","RosterSHA256"):check(matches(b[k],64) and o[k]==b[k])
        for k in ("NodeID","ValidatorAddress"):check(matches(i[k],40) and o[k]==i[k])
        check(all(o[k] is False for k in ("ProductionAuthorized","IndependentOperatorsAuthenticated","PublicRPCEnabled")))
        check(type(o["Running"]) is bool and type(o["CatchingUp"]) is bool and type(o["LatestHeight"]) is int and 0<=o["LatestHeight"]<2**53)
        when=datetime.fromisoformat(o["ObservedAt"].replace("Z","+00:00"));check(when.tzinfo is not None)
        age=now-when.timestamp();check(age>=-2)
        status="stopped" if not o["Running"] else "stale" if age>15 else "syncing" if o["CatchingUp"] else "observed"
        result={"slot":slot,"status":status,"network":o["Network"],"genesis_sha256":o["GenesisSHA256"],"roster_sha256":o["RosterSHA256"],
                "node_id":o["NodeID"],"validator_address":o["ValidatorAddress"],"latest_height":o["LatestHeight"],"checkpoint":None}
        p=o["Point"]
        if status=="observed" and p is not None:
            check(type(p["Height"]) is int and 2<=p["Height"]<=o["LatestHeight"]-2 and p["GenesisRoot"]==ROOT and p["MonetaryMembershipsVerified"]==3)
            check(all(matches(p[k],64) for k in ("AppHash","BlockHash","FollowingBlockHash","ArchivePin")))
            result["checkpoint"]={"height":p["Height"],"app_hash":p["AppHash"],"block_hash":p["BlockHash"],"following_block_hash":p["FollowingBlockHash"],"archive_pin":p["ArchivePin"]}
        result["proof_reverified"]=False
        if result["checkpoint"] is not None and verifier is not None:
            try:
                verifier.verify(path,o,result)
                result["proof_reverified"]=True
            except (OSError,ValueError,TypeError,KeyError,AttributeError,subprocess.SubprocessError):
                result["proof_error"]="PROOF_NOT_VERIFIED"
        return result
    except FileNotFoundError:return {"slot":slot,"status":"unobserved","checkpoint":None}
    except (OSError,ValueError,TypeError,KeyError,AttributeError,OverflowError):return {"slot":slot,"status":"invalid","checkpoint":None}
def inspect(root=None,now=None,verifier=None):
    root=Path.home().resolve() if root is None else Path(root).resolve()
    now=time.time() if now is None else now
    rows=[observation(root,s,now,verifier) for s in range(1,5)]
    active=[r for r in rows if r["status"]=="observed"]
    warnings=[];agreement="unavailable"
    identified=[r for r in rows if "network" in r]
    identities={(r["network"],r["genesis_sha256"],r["roster_sha256"]) for r in identified}
    if len(identities)>1:warnings.append("NETWORK_OR_GENESIS_MISMATCH")
    if any(len({r[k] for r in identified})!=len(identified) for k in ("node_id","validator_address")):warnings.append("DUPLICATE_IDENTITY")
    if len(active)<3:warnings.append("FEWER_THAN_THREE_FRESH_OBSERVATIONS")
    if any(r["status"]=="invalid" for r in rows):warnings.append("INVALID_OBSERVATION")
    checkpoints={}
    for r in active:
        p=r["checkpoint"]
        if p is not None:checkpoints.setdefault(p["height"],[]).append(p)
    if not ("NETWORK_OR_GENESIS_MISMATCH" in warnings or "DUPLICATE_IDENTITY" in warnings):
        for height,points in checkpoints.items():
            if len({(p["app_hash"],p["block_hash"],p["following_block_hash"],p["archive_pin"]) for p in points})>1:
                warnings.append("SAME_HEIGHT_CHECKPOINT_DIVERGENCE");agreement="divergent";break
        else:
            if len(active)==4 and any(len(p)==4 for p in checkpoints.values()):agreement="four_peer_reported_match"
            elif len(active)>=2:agreement="no_common_four_peer_checkpoint"
    verified=sum(r.get("proof_reverified") is True for r in rows)
    if verifier is not None and any("proof_error" in r for r in rows):warnings.append("PROOF_NOT_VERIFIED")
    return {"verified_checkpoint_count":verified,"verification_enabled":verifier is not None,"schema":"inpinity.local-validator-monitor.v1","nodes":rows,"fresh_observations":len(active),"checkpoint_agreement":agreement,
            "warnings":warnings,"local_files_only":True,"signatures_reverified":False,"quorum_verified":False,
            "independent_operators_authenticated":False,"production_authorized":False}


class FixedSetVerifier:
    """Optional operator-selected executable and Genesis trust pin.
    A verified historical quorum is not proof of present liveness,
    individual reporter identity or independent operators.
    """
    def __init__(self,binary,binary_pin,genesis_pin):
        self.binary=Path(binary).absolute();self.pin=binary_pin;self.genesis_pin=genesis_pin
        check(matches(binary_pin,64) and matches(genesis_pin,64))
        self.lock=threading.Lock()
        self.check_binary()
    def check_binary(self):
        info=self.binary.lstat()
        check(stat.S_ISREG(info.st_mode) and 0<info.st_size<=512*1024*1024)
        with self.binary.open("rb") as f:check(hashlib.file_digest(f,"sha256").hexdigest()==self.pin)
    def verify(self,home,doc,result):
        check(result["genesis_sha256"]==self.genesis_pin)
        if not self.lock.acquire(blocking=False):raise ValueError("verifier busy")
        try:
            self.check_binary()
            config=home/"config";check(stat.S_ISDIR(config.lstat().st_mode))
            genesis=config/"genesis.json";info=genesis.lstat()
            check(stat.S_ISREG(info.st_mode) and 0<info.st_size<=64*1024*1024)
            proof=json.dumps(doc["Proof"],separators=(",",":")).encode()
            check(0<len(proof)<=2*1024*1024)
            p=subprocess.run([str(self.binary),"--native-four",str(genesis),self.genesis_pin],
                             input=proof,capture_output=True,timeout=5,check=True)
            check(len(p.stdout)<=16384)
            v=json.loads(p.stdout);c=result["checkpoint"]
            check(v["Schema"]=="inpinity.four-native-verified.v1" and v["Network"]==result["network"] and v["GenesisSHA256"]==self.genesis_pin
                  and v["Height"]==c["height"] and v["AppHash"]==c["app_hash"] and v["BlockHash"]==c["block_hash"]
                  and v["FollowingBlockHash"]==c["following_block_hash"] and v["MembershipsVerified"]==3
                  and all(v[k] is False for k in ("HeldClaimsVerified","IndependentOperatorsAuthenticated","ProductionAuthorized")))
            # ArchivePin and the observation's freshness are not proven by this bundle.
        finally:self.lock.release()
