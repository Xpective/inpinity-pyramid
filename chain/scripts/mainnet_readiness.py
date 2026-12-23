"""Read-only Mainnet release review. Reuses the existing F/H masterplan.
Tracked source presence, compiled profile claims and CI observations are
separate evidence classes; none grants acceptance or activation.
"""
import argparse,hashlib,json,re,subprocess
from pathlib import Path
from block_evidence import ROOT,digest,require
from documentation_audit import PRODUCTION_MASTER,production_gates
from testnet_readiness import ci_observations,load
import production_readiness as legacy
import ai_production_review as ai

ROOT_DIR=Path(__file__).resolve().parents[2]
SCHEMA="inpinity.mainnet-readiness.review.v1"
# Prefix inventory only, not a call graph or compiled module inventory.
AREAS={
 "F1":("Genesis","chain/artifacts/genesis/","chain/scripts/","chain/x/pyramid/"),
 "F2":("Recovery","chain/app/","chain/scripts/"),
 "F3":("Block-slot contract","chain/x/pyramid/","chain/offchain/monetary/"),
 "F4":("Merkle protocol","chain/x/pyramid/merkle/"),
 "F5":("Independent execution","chain/app/","chain/cmd/checkpointverify/"),
 "F6":("Native INPI","chain/x/monetary/","chain/app/"),
 "H1":("Monetary settlement","chain/x/monetary/"),
 "H2":("Burn and IBC supply","chain/x/monetary/","chain/app/"),
 "H3":("Rarity settlement","chain/x/monetary/","chain/x/subbatch/"),
 "H4":("Rarity fairness","chain/x/monetary/","chain/x/citizen/"),
 "H5":("Epoch continuity","chain/offchain/monetary/","chain/x/monetary/"),
 "H6":("Trust and proofs","chain/cmd/checkpointverify/","chain/scripts/"),
 "H7":("Pi/Phi foundry","chain/x/pyramid/","chain/scripts/"),
 "H8":("Validator operations","chain/x/validator/","chain/app/","chain/scripts/"),
 "H9":("Upgrades","chain/app/","chain/scripts/"),
 "H10":("Creator ecosystem","chain/x/creator/","chain/x/citizen/","chain/x/tokenfactory/"),
}
def git(root,*args):
    return subprocess.check_output(["git","-C",str(root),*args],timeout=10)
def checkout(root):
    revision=git(root,"rev-parse","HEAD").decode("ascii").strip()
    clean=not git(root,"status","--porcelain","--untracked-files=no").strip()
    require(re.fullmatch(r"[a-f0-9]{40}",revision),"checkout revision")
    return revision,clean
def build(masterplan,revision,clean,files,ci,ai_review,compiled=None):
    require(type(revision) is str and re.fullmatch(r"[a-f0-9]{40}",revision) and type(clean) is bool,"checkout identity")
    gates=production_gates(masterplan)
    require(len(files)==len(set(files)) and len(files)<=50000,"tracked source inventory")
    observations=ci_observations(ci,revision)
    groups=[]
    for group,(label,*prefixes) in AREAS.items():
        rows=[x for x in gates if x["id"].split(".")[0]==group]
        count=sum(any(f.startswith(prefix) for prefix in prefixes) for f in files)
        groups.append({"id":group,"label":label,"gates":rows,"tracked_path_count":count,
                       "source_presence_is_acceptance":False})
    module_names=sorted({f.split("/")[2] for f in files if f.startswith("chain/x/") and len(f.split("/"))>3})
    require(ai_review["schema"]=="inpinity.ai.production-review.v1" and ai_review["production_authorized"] is False
            and ai_review["live_state_inspected"] is False,"AI review scope")
    ai_rows=ai_review["gates"]
    require([x["id"] for x in ai_rows]==["AI-P0-%02d"%i for i in range(1,11)] and all(x["status"] in ("open","blocked") for x in ai_rows),"AI gate inventory")
    profile=None
    if compiled is not None:
        p=legacy.compiled(compiled)
        require(clean and compiled["revision"]==revision and compiled["modified"]=="false","compiled revision mismatch")
        profile={"profile_sha256":digest(compiled),"registered_modules":sorted(p["registered_modules"]),
                 "denom":p["default_bond_denom"],"scope":"supplied-legacy-compiled-report-not-reexecuted",
                 "live_verified":False}
    success=sum(x["reported"] is not None and x["reported"]["status"]=="completed" and x["reported"]["conclusion"]=="success" for x in observations)
    body={"schema":SCHEMA,"genesis_root":ROOT,"revision":revision,"tracked_checkout_clean":clean,
          "masterplan_sha256":hashlib.sha256(masterplan.encode("utf-8")).hexdigest(),
          "gate_count":len(gates),"document_checked":sum(x["document_checked"] for x in gates),"formal_acceptance_verified":0,
          "groups":groups,"tracked_module_directories":module_names,"compiled_legacy_profile":profile,
          "ci":observations,"reported_successful_workflows":success,"ci_source_authenticated":False,
          "ai_source_review_sha256":digest(ai_review),"ai_gates":ai_rows,
          "status":"REVIEW_REQUIRED","public_testnet_authorized":False,"mainnet_authorized":False,
          "migration_authorized":False,"production_authorized":False,"live_state_inspected":False,
          "formal_gate_closure_inferred":False}
    return {"body":body,"report_sha256":digest(body)}
def inspect(root=ROOT_DIR,ci=None,compiled=None):
    root=Path(root).resolve()
    revision,clean=checkout(root)
    path=root/PRODUCTION_MASTER
    require(path.is_file() and not path.is_symlink() and path.resolve().is_relative_to(root),"masterplan file")
    raw=path.read_bytes();require(len(raw)<=4*1024*1024,"masterplan size")
    files=sorted(filter(None,git(root,"ls-files","-z","chain","explorer").decode("utf-8").split(chr(0))))
    result=build(raw.decode("utf-8"),revision,clean,files,[] if ci is None else ci,ai.inspect(root),compiled)
    require(checkout(root)==(revision,clean) and path.read_bytes()==raw,"checkout changed during review")
    return result
def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ci",type=Path,help="optional exact-revision CI observations; not authenticated")
    parser.add_argument("--compiled",type=Path,help="optional legacy compiled architecture report")
    a=parser.parse_args()
    print(json.dumps(inspect(ci=None if a.ci is None else load(a.ci),compiled=None if a.compiled is None else load(a.compiled)),indent=2,sort_keys=True))
if __name__=="__main__":main()
