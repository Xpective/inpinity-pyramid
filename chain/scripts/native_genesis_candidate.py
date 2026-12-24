"""Detached native Genesis candidate manifest, not an executable release.
No private keys, live home, node startup or allocation authorization.
"""
import argparse,base64,hashlib,json,re,stat,subprocess
from pathlib import Path
from block_evidence import ROOT,digest,require,number
import release_check as release
import merkle_freeze_candidate as freeze
import native_row_economy as economy
from upgrade_manifest_lab import binary_hash

SCHEMA="inpinity.native-genesis-candidate.v1"
NETWORK=re.compile(r"inpinity-(?:testnet-[a-z0-9][a-z0-9-]{0,30}|mainnet-review-[a-z0-9][a-z0-9-]{0,24}|local-[a-f0-9]{24})")
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(v):return isinstance(v,str) and re.fullmatch(r"[a-f0-9]{64}",v) is not None
def read(path,limit):
    require(stat.S_ISREG(path.lstat().st_mode),"regular non-symlink input required")
    with path.open("rb") as f:raw=f.read(limit+1)
    require(0<len(raw)<=limit,"input size");return raw
def public_key(v):
    require(type(v) is dict and v["type"]=="tendermint/PubKeyEd25519","consensus key type")
    key=base64.b64decode(v["value"],validate=True)
    require(len(key)==32 and base64.b64encode(key).decode()==v["value"],"consensus key encoding")
    return key
def validators(doc):
    vals=doc["validators"]
    require(type(vals) is list and 1<=len(vals)<=4,"candidate validator inventory")
    rows=[]
    for v in vals:
        key=public_key(v["pub_key"]);address=sha(key)[:40].upper();power=number(v["power"])
        require(v["address"]==address and 0<power<=economy.POWER_LIMIT,"consensus identity or power")
        rows.append({"address":address,"public_key_hex":key.hex(),"power":str(power)})
    require(len({x["address"] for x in rows})==len(rows),"duplicate consensus validator")
    total=sum(int(x["power"]) for x in rows)
    require(total<=economy.POWER_LIMIT,"total consensus power")
    return sorted(rows,key=lambda x:x["address"])
def build(raw,binary_sha,binary_size,revision,trail,proof):
    require(pin(binary_sha) and type(binary_size) is int and binary_size>0 and isinstance(revision,str) and re.fullmatch(r"[a-f0-9]{40}",revision),"binary or revision identity")
    doc=json.loads(raw,object_pairs_hook=release.unique)
    network=doc["chain_id"]
    require(type(network) is str and NETWORK.fullmatch(network) and number(doc["initial_height"])==1,"separate fresh review network required")
    require(doc.get("app_hash","") in ("",None),"nonempty initial app hash")
    state=doc["app_state"];p=state["pyramid"]
    require("inpinity_monetary" not in state,"monetary state import not supported")
    require(number(p["schema_version"])==1 and number(p["genesis_complete_rows"])==1000 and number(p["genesis_slot_count"])==1000000
            and base64.b64decode(p["genesis_slot_root"],validate=True).hex()==ROOT,"pyramid Genesis identity")
    require(release.verify_trail(trail) and trail["genesis_slot_root"]==ROOT,"canonical artifact trail")
    payloads={x["kind"]:x["payload"] for x in trail["steps"]}
    for name,integer in (("pi","3"),("phi","1")):
        packed=payloads[name+"_compressed_artifact"];plain=payloads[name+"_uncompressed_digits"]
        data=release.decode_archive(p[name+"_digits_gzip"],packed["bytes"])
        require(p[name+"_integer_part"]==integer and sha(data)==packed["sha256"]
                and number(p[name+"_digits_uncompressed_length"])==plain["bytes"]==1000000
                and base64.b64decode(p[name+"_digits_sha256"],validate=True).hex()==plain["sha256"],"canonical digit artifact mismatch")
    require(proof["descriptor_sha256"]==freeze.PIN and proof["format_frozen"] is False and pin(proof["corpus_sha256"]),"draft proof corpus")
    require(state["staking"]["params"]["bond_denom"]==state["mint"]["params"]["mint_denom"]=="uinpi","native denomination")
    gov=state["gov"]["params"]
    for field in ("min_deposit","expedited_min_deposit"):
        require(type(gov[field]) is list and bool(gov[field]) and all(x["denom"]=="uinpi" for x in gov[field]),"governance denomination")
    bank=release.bank_summary(state["bank"],"uinpi")
    require(set(bank["supply"])=={"uinpi"} and 0<int(bank["supply"]["uinpi"])<=economy.CAP,"native Genesis cap or foreign balance")
    vals=validators(doc)
    total=sum(int(x["power"]) for x in vals)
    require(total*economy.UNIT<=int(bank["supply"]["uinpi"]),"validator power exceeds Genesis supply")
    body={"schema":SCHEMA,"status":"DRAFT_REVIEW_NOT_AUTHORIZED","chain_id":network,"initial_height":1,
          "candidate_reward_start_height":2,"genesis_sha256":sha(raw),"genesis_bytes":len(raw),"genesis_root":ROOT,
          "rows":1000,"slots":1000000,"archived_decimal_digits_per_constant":1000000,"used_decimal_digits_per_constant":999999,
          "artifact_provenance":trail,"proof_contract":proof,"binary_sha256":binary_sha,"binary_bytes":binary_size,
          "source_revision_declared":revision,"binary_revision_authenticated":False,"denom":"uinpi","decimals":18,
          "candidate_power_reduction":str(economy.UNIT),"gross_cap_units":str(economy.CAP),"bank":bank,
          "genesis_funding_plan":economy.planned_genesis_review(int(bank["supply"]["uinpi"])),
          "validators":vals,"total_power":str(total),"required_power":str(2*total//3+1),
          "app_state_canonical_sha256":digest(state),"app_state_modules":sorted(state),
          "local_fixture_network":network.startswith("inpinity-local-"),
          "sdk_genesis_validation_reexecuted":False,"staking_pool_and_account_ownership_verified":False,
          "genesis_allocations_approved":False,"merkle_frozen":False,"independent_builders_authenticated":False,
          "public_testnet_authorized":False,"mainnet_authorized":False,"production_authorized":False}
    return {"body":body,"manifest_sha256":digest(body)}
def inspect(genesis,binary,revision,expected=None):
    raw=read(genesis,64*1024*1024);require(stat.S_ISREG(binary.lstat().st_mode),"regular binary required")
    bs,size=binary_hash(binary)
    trail=release.build_trail(release.BASE);proof=freeze.inspect(freeze.PIN)
    result=build(raw,bs,size,revision,trail,proof)
    require(expected is None or expected==result["manifest_sha256"],"candidate manifest pin mismatch")
    require(read(genesis,64*1024*1024)==raw and binary_hash(binary)==(bs,size),"candidate bytes changed")
    return result
def validate_manifest(doc,expected,require_planned_supply=False):
    b=doc["body"]
    require(pin(expected) and doc["manifest_sha256"]==expected==digest(b) and b["schema"]==SCHEMA
            and b["genesis_root"]==ROOT and b["denom"]=="uinpi" and b["decimals"]==18
            and b["status"]=="DRAFT_REVIEW_NOT_AUTHORIZED" and all(b[k] is False for k in ("genesis_allocations_approved","merkle_frozen","public_testnet_authorized","mainnet_authorized","production_authorized")),"candidate manifest scope or pin")
    require(pin(b["genesis_sha256"]) and pin(b["binary_sha256"]) and b["gross_cap_units"]==str(economy.CAP)
            and b["candidate_power_reduction"]==str(economy.UNIT) and b["candidate_reward_start_height"]==2,"candidate monetary scope")
    if "genesis_funding_plan" in b:
        plan=economy.planned_genesis_review(int(b["bank"]["supply"]["uinpi"]))
        require(b["genesis_funding_plan"]==plan,"Genesis funding plan mismatch")
    if require_planned_supply:
        require("genesis_funding_plan" in b and b["genesis_funding_plan"]["matches_planned_supply"] is True,
                "fresh Genesis does not match planned total")
    return b
def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--genesis",type=Path,required=True);p.add_argument("--binary",type=Path,required=True)
    p.add_argument("--revision",required=True);p.add_argument("--expect")
    p.add_argument("--require-planned-supply",action="store_true");a=p.parse_args()
    result=inspect(a.genesis,a.binary,a.revision,a.expect)
    validate_manifest(result,result["manifest_sha256"],a.require_planned_supply)
    print(json.dumps(result,indent=2,sort_keys=True))
if __name__=="__main__":main()
