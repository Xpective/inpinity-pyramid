"""Candidate-bound source coverage and monetary projection review.
The supplied lexical report is retained by byte hash, not runtime reachability.
"""
import argparse,json
from pathlib import Path
from block_evidence import ROOT,digest,require
import native_genesis_candidate as candidate
import native_row_economy as n
import protocol_candidate as protocol

def build(manifest,manifest_pin,raw,inventory_pin):
    b=candidate.validate_manifest(manifest,manifest_pin)
    require(candidate.pin(inventory_pin) and candidate.sha(raw)==inventory_pin,"supply inventory byte pin")
    report=json.loads(raw,object_pairs_hook=candidate.release.unique);c=report["Coverage"];sites=report["Sites"];entries=c["Entries"]
    require(report["Schema"]=="inpinity.supply-path-inventory.study.v1" and c["Schema"]=="inpinity.supply-coverage-review.v1"
            and candidate.pin(report["SourceSHA256"]) and c["SourceSHA256"]==report["SourceSHA256"] and candidate.pin(c["RegistrySHA256"])
            and all(x[k] is False for x in (report,c) for k in ("RuntimeCoverageVerified","ProductionAuthorized","ReleaseReady")),"supply inventory scope")
    require(0<len(sites)<=20000 and len(sites)==len(entries)==c["Total"]==c["Pending"],"supply site inventory")
    counts={};ids=set()
    rules={x["Category"] for x in c["Rules"]}
    for i,(site,entry) in enumerate(zip(sites,entries)):
        key=entry["ID"];category=entry["Category"]
        require(candidate.pin(key) and key not in ids and entry["SiteIndex"]==i and category==site["Review"]
                and category in rules and entry["Status"]=="OPEN_SITE_REVIEW","supply review entry")
        ids.add(key);counts[category]=counts.get(category,0)+1
    require(counts.get("UNCLASSIFIED_MANUAL_REVIEW",0)==c["Unclassified"]
            and counts.get("BANK_SUPPLY_PRIMITIVE_REVIEW",0)>0 and counts.get("IBC_NATIVE_ESCROW_VOUCHER_SEPARATION_REVIEW",0)>0,"supply category coverage")
    genesis=int(b["bank"]["supply"]["uinpi"]);n.d.amount(genesis,1)
    heights=[1,2,3,1000001,1000002,n.boundary(1)+1,n.boundary(1)+2,n.boundary(2)+1,n.boundary(2)+2]
    points=[]
    for h in heights:
        v=protocol.protocol_at(h,1,2,genesis)
        ordinal=v["ordinal"];p=n.project(ordinal,genesis)
        require(p["gross"]-p["burned"]==p["net"] and p["gross"]<=n.CAP,"projected conservation")
        points.append({"height":str(h),"ordinal":str(ordinal),"epoch":str(v["epoch"]),"issued":str(v["issued"]),
                       "gross":str(p["gross"]),"regular_burned":str(p["burned"]),"net_before_external_burns":str(p["net"]),"unissued":str(p["unissued"])})
    end=n.project(n.MAX,genesis)
    require(end["gross"]<=n.CAP and end["net"]==end["gross"]-end["burned"],"long horizon cap")
    body={"schema":"inpinity.native-supply-release-review.v1","manifest_sha256":manifest_pin,"inventory_bytes_sha256":inventory_pin,
          "source_sha256_reported":report["SourceSHA256"],"registry_sha256_reported":c["RegistrySHA256"],"pending_sites":c["Pending"],
          "category_counts":counts,"points":points,"long_horizon":{"gross":str(end["gross"]),"regular_burned":str(end["burned"]),"net":str(end["net"])},
          "gross_cap_units":str(n.CAP),"burn_reopens_mint_capacity":False,"external_burns_projected":False,
          "inventory_source_revision_authenticated":False,"dynamic_dispatch_verified":False,"runtime_coverage_verified":False,
          "production_authorized":False,"release_ready":False}
    return {"body":body,"report_sha256":digest(body)}
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("manifest","inventory"):p.add_argument("--"+name,type=Path,required=True)
    for name in ("manifest-pin","inventory-pin"):p.add_argument("--"+name,required=True)
    a=p.parse_args()
    manifest=json.loads(candidate.read(a.manifest,4*1024*1024),object_pairs_hook=candidate.release.unique)
    print(json.dumps(build(manifest,a.manifest_pin,candidate.read(a.inventory,32*1024*1024),a.inventory_pin),indent=2,sort_keys=True))
if __name__=="__main__":main()
