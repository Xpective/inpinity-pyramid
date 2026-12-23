"""Deterministic offline four-operator REVIEW kit. Never a deployable network.
Only public Genesis, a supplied candidate binary, signed review roster
and detached evidence reports. No private keys or node configuration.
"""
import argparse,json,os,tarfile,tempfile,io,hashlib
from pathlib import Path
from block_evidence import digest,require
import native_genesis_candidate as candidate
import testnet_operator_review as operator

def canonical(x):return json.dumps(x,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()
def load(path):return json.loads(candidate.read(path,4*1024*1024),object_pairs_hook=candidate.release.unique)
def account_scope(report,b,pin):
    require(candidate.pin(pin) and digest(report)==pin,"detached account review pin")
    require(report["schema"]=="inpinity.native-genesis-accounts.review.v1" and report["genesis_sha256"]==b["genesis_sha256"]
            and report["network"]==b["chain_id"] and report["supply_units"]==b["bank"]["supply"]["uinpi"]
            and report["total_power"]==b["total_power"] and report["validators"]==4 and report["direct_bonded_profile"] is True
            and report["production_authorized"] is False,"account review scope")
    vals=[report[x] for x in ("supply_units","bonded_units","nonbonded_balance_units")]
    import re
    require(all(type(x) is str and re.fullmatch(r"0|[1-9][0-9]{0,29}",x) for x in vals),"account amounts")
    supply,bonded,liquid=map(int,vals)
    require(bonded+liquid==supply and int(b["total_power"])*10**18<=bonded,"account conservation")
def package(genesis,binary,manifest,manifest_pin,accounts,accounts_pin,rows,roster_pin,attestations,output):
    b=candidate.validate_manifest(manifest,manifest_pin)
    require(b["chain_id"].startswith("inpinity-testnet-") and len(b["validators"])==4,"separate four-validator candidate")
    # Replay the existing candidate byte inspection against retained pin.
    require(candidate.inspect(genesis,binary,b["source_revision_declared"],manifest_pin)==manifest,"candidate replay mismatch")
    account_scope(accounts,b,accounts_pin)
    reviewed=operator.verify(manifest,manifest_pin,rows,roster_pin,attestations)
    require(reviewed["body"]["all_single_outages_retain_quorum"],"single outage quorum required")
    entries={"candidate.json":canonical(manifest),"accounts.json":canonical(accounts),
             "operator-roster.json":canonical(operator.roster(manifest,manifest_pin,rows)),
             "operator-attestations.json":canonical(sorted(attestations,key=lambda x:x["statement"]["operator"]["validator_address"])),
             "operator-review.json":canonical(reviewed)}
    files={k:{"sha256":candidate.sha(v),"bytes":len(v)} for k,v in entries.items()}
    files["genesis.json"]={"sha256":b["genesis_sha256"],"bytes":b["genesis_bytes"]}
    files["candidate-binary"]={"sha256":b["binary_sha256"],"bytes":b["binary_bytes"]}
    body={"schema":"inpinity.testnet.review-kit.v1","manifest_sha256":manifest_pin,"accounts_review_sha256":accounts_pin,
          "operator_roster_sha256":roster_pin,"operator_review_sha256":reviewed["report_sha256"],"chain_id":b["chain_id"],"files":files,
          "archive_format":"ustar-fixed-metadata-v1","accounts_report_source_authenticated":False,
          "independent_builders_authenticated":False,"independent_operators_authenticated":False,
          "multi_operator_binary_startup_verified":False,"private_keys_included":False,
          "public_testnet_ready":False,"deployment_authorized":False,"production_authorized":False}
    meta={"body":body,"kit_sha256":digest(body)};entries["REVIEW.json"]=canonical(meta)
    output=Path(output).absolute();require(not os.path.lexists(output),"fresh output required")
    def add(tar,name,stream,size):
        info=tarfile.TarInfo(name);info.size=size;info.mode=0o600;info.mtime=0;info.uid=0;info.gid=0
        tar.addfile(info,stream)
    with tempfile.NamedTemporaryFile(dir=output.parent) as tmp:
        with tarfile.open(fileobj=tmp,mode="w",format=tarfile.USTAR_FORMAT) as tar:
            for name in sorted(set(entries)|{"genesis.json","candidate-binary"}):
                if name in entries:add(tar,name,io.BytesIO(entries[name]),len(entries[name]))
                else:
                    path=genesis if name=="genesis.json" else binary
                    with path.open("rb") as f:add(tar,name,f,files[name]["bytes"])
        tmp.flush();os.fsync(tmp.fileno())
        # Re-read every fixed member and compare to the manifest before
        # publishing. No extractall or archive-controlled paths.
        with tarfile.open(tmp.name,"r:") as tar:
            members=tar.getmembers();require([x.name for x in members]==sorted(set(entries)|{"genesis.json","candidate-binary"}),"kit inventory")
            for member in members:
                expect=files.get(member.name,{"sha256":candidate.sha(entries["REVIEW.json"]),"bytes":len(entries["REVIEW.json"])})
                require(member.isfile() and member.size==expect["bytes"] and hashlib.file_digest(tar.extractfile(member),"sha256").hexdigest()==expect["sha256"],"kit member bytes changed")
        with open(tmp.name,"rb") as f:archive_sha=hashlib.file_digest(f,"sha256").hexdigest()
        os.link(tmp.name,output)
    return {**meta,"archive_sha256":archive_sha,"archive_bytes":output.stat().st_size}
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("genesis","binary","manifest","accounts","roster","attestations","output"):p.add_argument("--"+name,type=Path,required=True)
    for name in ("manifest-pin","accounts-pin","roster-pin"):p.add_argument("--"+name,required=True)
    a=p.parse_args()
    print(json.dumps(package(a.genesis,a.binary,load(a.manifest),a.manifest_pin,load(a.accounts),a.accounts_pin,
                              load(a.roster),a.roster_pin,load(a.attestations),a.output),indent=2,sort_keys=True))
if __name__=="__main__":main()
