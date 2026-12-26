"""Read-only Mainnet release review. Reuses the existing F/H masterplan.
Tracked source presence, compiled profile claims and CI observations are
separate evidence classes; none grants acceptance or activation.
"""
import argparse,hashlib,json,re,subprocess
from pathlib import Path
from block_evidence import ROOT,digest,require
from documentation_audit import PRODUCTION_MASTER,production_gates
from testnet_readiness import ci_observations,ci_blockers,load
import production_readiness as legacy
import ai_production_review as ai

ROOT_DIR=Path(__file__).resolve().parents[2]
SCHEMA="inpinity.mainnet-readiness.review.v1"
# Prefix inventory only, not a call graph or compiled module inventory.
AREAS={
 "F1":("Genesis","artifacts/genesis/","chain/scripts/","chain/x/pyramid/"),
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
# Review priorities summarize the existing normative gate groups; they
# neither create new gate IDs nor decide activation. In particular,
# optional AI and ecosystem features are not implicitly mandatory for
# an earlier limited release: a scope decision needs separate approval.
REVIEW_PRIORITIES={
 "F1":("release","Independent canonical Genesis reproduction and approved allocation",["F1.1","F1.2","F1.3","F1.4"]),
 "F2":("runtime","Release-binary history of 100+ blocks, independent snapshot trust and measured recovery failures",["F2.1","F2.2","F2.3","F2.4"]),
 "F3":("decision","Owner-approved DEC-002 height/slot/claim and epoch contract before activation",["F3.1","F3.2","F3.3","F3.4"]),
 "F4":("decision","Independent byte-level proof review, fuzzing and signed Merkle format freeze",["F4.1","F4.2","F4.3","F4.4"]),
 "F5":("operator","Independent execution on separate machines and authenticated same-chain comparison",["F5.1","F5.2","F5.3","F5.4"]),
 "F6":("release","Regular native release and complete staking, wallet and activation acceptance",["F6.1","F6.2","F6.3","F6.4"]),
 "H1":("decision","Approve monetary constitution, single authority and funded liability settlement",["H1.1","H1.2","H1.3","H1.4","H1.5","H1.6","H1.7"]),
 "H2":("security","Eliminate unmediated native bank paths; signed slashing, rotation and IBC coverage",["H2.1","H2.2","H2.3","H2.4","H2.5","H2.6","H2.7"]),
 "H3":("runtime","Approve and exercise ordinary native rarity messages and complete actual fee receipts",["H3.1","H3.2","H3.3","H3.4","H3.5","H3.6","H3.7"]),
 "H4":("decision","Approve fairness, budgets, anti-farming economics and participant rules",["H4.1","H4.2","H4.3","H4.4","H4.5","H4.6","H4.7"]),
 "H5":("decision","Approve first reward height and row-aligned epoch transitions; long-horizon safety",["H5.1","H5.2","H5.3","H5.4","H5.5","H5.6","H5.7"]),
 "H6":("security","Dynamic validator-set light client and independent, renewable trust anchors",["H6.1","H6.2","H6.3","H6.4","H6.5","H6.6","H6.7"]),
 "H7":("runtime","Independently verified digit ranges and availability without consensus halt",["H7.1","H7.2","H7.3","H7.4","H7.5","H7.6","H7.7"]),
 "H8":("operator","Four independently administered validators, WAN/sentry isolation and signer recovery",["H8.1","H8.2","H8.3","H8.4","H8.5","H8.6","H8.7"]),
 "H9":("runtime","Production-equivalent old/new daemon migration with preserved liabilities and recovery",["H9.1","H9.2","H9.3","H9.4","H9.5","H9.6","H9.7"]),
 "H10":("decision","Approved creator/citizen/tokenfactory rights, settlement and ecosystem boundaries",["H10.1","H10.2","H10.3","H10.4","H10.5","H10.6","H10.7"]),
}
REVIEW_ORDER=("F3","F4","H1","H2","H5","F1","F6","F2","F5","H8","H6","H9","H7","H3","H4","H10")

def priority_review(gates,files):
    require(set(REVIEW_PRIORITIES)==set(AREAS)==set(REVIEW_ORDER) and len(REVIEW_ORDER)==16,"review group inventory")
    known={g["id"] for g in gates}
    assigned=[]
    queue=[]
    for group in REVIEW_ORDER:
        kind,reason,ids=REVIEW_PRIORITIES[group]
        require(set(ids)=={g for g in known if g.split(".")[0]==group} and len(ids)==len(set(ids)),"review gate coverage")
        assigned.extend(ids)
        queue.append({"group":group,"review_kind":kind,"next_acceptance":reason,"gate_ids":ids,
                      "status":"REVIEW_REQUIRED","formal_acceptance_verified":False})
    require(len(assigned)==len(known)==94 and set(assigned)==known,"review gate coverage")
    return {"schema":"inpinity.production-review-priorities.v1","queue":queue,
            "priority_order_proposed":True,"release_scope_approved":False,"formal_acceptance_verified":False,
            "automatic_activation":False}

def git(root,*args):
    return subprocess.check_output(["git","-C",str(root),*args],timeout=10)
def checkout(root):
    revision=git(root,"rev-parse","HEAD").decode("ascii").strip()
    clean=not git(root,"status","--porcelain","--untracked-files=no").strip()
    require(re.fullmatch(r"[a-f0-9]{40}",revision),"checkout revision")
    return revision,clean
# Attach supplied artifact references to EXISTING production gates only.
# An independently retained manifest pin checks integrity, not origin,
# execution, coverage or approval. CI remains the existing observation field.
EVIDENCE_KINDS={
    "capability":("H2","H9"),
    "state-proof":("F4","H6"),
    "migration":("F2","H9"),
    "ci":tuple(AREAS),
}

def evidence_review(manifest,pin,revision,gates):
    if manifest is None:
        require(pin is None,"evidence pin without manifest")
        return {"entries":[],"manifest_sha256":None,"source_authenticated":False,"formal_acceptance_verified":False}
    require(type(manifest) is dict and set(manifest)=={"revision","entries"} and manifest["revision"]==revision,
            "evidence revision mismatch")
    require(type(pin) is str and re.fullmatch(r"[a-f0-9]{64}",pin) and digest(manifest)==pin,"evidence pin mismatch")
    rows=manifest["entries"]
    require(type(rows) is list and len(rows)<=500,"evidence inventory bound")
    known={g["id"] for g in gates}
    seen=set();out=[]
    for row in rows:
        require(type(row) is dict and set(row)=={"gate_id","kind","artifact_sha256","reference","result"},"evidence fields")
        gate,kind,sha,ref,result=(row[k] for k in ("gate_id","kind","artifact_sha256","reference","result"))
        require(type(gate) is str and gate in known and type(kind) is str and kind in EVIDENCE_KINDS
                and gate.split(".")[0] in EVIDENCE_KINDS[kind],"evidence gate/kind mismatch")
        require(type(sha) is str and re.fullmatch(r"[a-f0-9]{64}",sha) and sha!="0"*64
                and type(ref) is str and 0<len(ref)<=512 and type(result) is str
                and result in ("pass","fail","pending"),"invalid evidence reference")
        key=(gate,kind,sha)
        require(key not in seen,"duplicate evidence")
        seen.add(key);out.append(dict(row))
    return {"entries":sorted(out,key=lambda r:(r["gate_id"],r["kind"],r["artifact_sha256"])),
            "manifest_sha256":pin,"source_authenticated":False,"formal_acceptance_verified":False}

def release_scope(decisions):
    """Project the decision register into a review queue. Never grant activation."""
    policy = (
        ("002", "block_slot", "OPEN", "required"),
        ("003", "rarity_economics", "OPEN", "disabled"),
        ("007", "emission_calendar", "OPEN", "required"),
        ("008", "native_inpi", "TEILWEISE ACCEPTED", "required"),
        ("021", "ibc_eureka", "später", "deferred"),
        ("022", "evm", "optional, nicht v1.0", "disabled"),
    )
    rows = []
    for number, feature, expected, scope in policy:
        key = "DEC-" + number
        sections = re.findall(r"^### " + key + r" [^\n]*\n(.*?)(?=^#{1,3} |\Z)", decisions, re.M | re.S)
        require(len(sections) == 1, "missing or duplicate decision " + key)
        status = re.findall(r"^\*\*Status:\*\* ([^\n]+)", sections[0], re.M)
        require(len(status) == 1 and (status[0] == expected or
                (number in ("002", "003", "007", "008") and status[0].startswith(expected + " "))),
                "scope review required for " + key)
        rows.append({"decision": key, "feature": feature, "scope": scope, "status": status[0]})
    return {"decisions_sha256": hashlib.sha256(decisions.encode()).hexdigest(),
            "matrix": rows, "unlisted": "disabled_pending_review",
            "release_scope_approved": False, "automatic_activation": False}


def gate_diagnostics(gates, registry, observations):
    """Route evidence for review. A passing reference is still unauthenticated."""
    roles = {"decision": "project_owner", "security": "independent_security_reviewer",
             "runtime": "runtime_maintainer", "operator": "network_operator", "release": "release_manager"}
    rows = []
    for group in priority_review(gates, [])["queue"]:
        for gate in group["gate_ids"]:
            entries = [e for e in registry["entries"] if e["gate_id"] == gate]
            results = {e["result"] for e in entries}
            state = ("failed" if "fail" in results else "pending" if "pending" in results
                     else "reported_only" if results else "missing")
            rows.append({"id": gate, "review_role": roles[group["review_kind"]],
                         "evidence": state, "required_review": group["next_acceptance"],
                         "formal_acceptance_verified": False})
    return {"gates": rows, "reported_ci_blockers": ci_blockers(observations),
            "supplemental_review_required": [
                {"id": key, "review_role": "runtime_maintainer" if key.startswith("SC.") else "project_owner",
                 "required_review": "DEC-022 and runtime acceptance" if key.startswith("SC.") else "funded economic lifecycle",
                 "evidence": "outside_registry", "formal_acceptance_verified": False}
                for key in ["SC." + str(i) for i in range(1, 9)] + ["K3", "K4", "K5"]],
            "roles_proposed_only": True, "formal_acceptance_verified": False}


def build(masterplan,revision,clean,files,ci,ai_review,compiled=None,evidence=None,evidence_pin=None):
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
    registry=evidence_review(evidence,evidence_pin,revision,gates)
    body={"schema":SCHEMA,"genesis_root":ROOT,"revision":revision,"tracked_checkout_clean":clean,
          "masterplan_sha256":hashlib.sha256(masterplan.encode("utf-8")).hexdigest(),
          "gate_count":len(gates),"document_checked":sum(x["document_checked"] for x in gates),"formal_acceptance_verified":0,
          "groups":groups,"review_priorities":priority_review(gates,files),"tracked_module_directories":module_names,"compiled_legacy_profile":profile,
          "ci":observations,"reported_successful_workflows":success,"ci_source_authenticated":False,
          "reported_ci_blockers":ci_blockers(observations),
          "evidence_registry":registry,"gate_diagnostics":gate_diagnostics(gates,registry,observations),
          "ai_source_review_sha256":digest(ai_review),"ai_gates":ai_rows,
          "status":"REVIEW_REQUIRED","public_testnet_authorized":False,"mainnet_authorized":False,
          "migration_authorized":False,"production_authorized":False,"live_state_inspected":False,
          "formal_gate_closure_inferred":False}
    return {"body":body,"report_sha256":digest(body)}
def inspect(root=ROOT_DIR,ci=None,compiled=None,evidence=None,evidence_pin=None):
    root=Path(root).resolve()
    revision,clean=checkout(root)
    path=root/PRODUCTION_MASTER
    require(path.is_file() and not path.is_symlink() and path.resolve().is_relative_to(root),"masterplan file")
    raw=path.read_bytes();require(len(raw)<=4*1024*1024,"masterplan size")
    files=sorted(filter(None,git(root,"ls-files","-z","chain","explorer","artifacts/genesis").decode("utf-8").split(chr(0))))
    result=build(raw.decode("utf-8"),revision,clean,files,[] if ci is None else ci,ai.inspect(root),compiled,evidence,evidence_pin)
    decisions=root/"docs/OPEN_DECISIONS.md"
    require(decisions.is_file() and not decisions.is_symlink() and decisions.resolve().is_relative_to(root),"decision register")
    decision_bytes=decisions.read_bytes()
    result["body"]["release_scope"]=release_scope(decision_bytes.decode("utf-8"))
    result["report_sha256"]=digest(result["body"])
    require(decisions.read_bytes()==decision_bytes and checkout(root)==(revision,clean) and path.read_bytes()==raw,"checkout changed during review")
    return result
def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ci",type=Path,help="optional exact-revision CI observations; not authenticated")
    parser.add_argument("--compiled",type=Path,help="optional legacy compiled architecture report")
    parser.add_argument("--evidence",type=Path,help="optional exact-revision supplied evidence manifest")
    parser.add_argument("--expect-evidence",help="independently retained evidence manifest SHA256")
    a=parser.parse_args()
    print(json.dumps(inspect(ci=None if a.ci is None else load(a.ci),compiled=None if a.compiled is None else load(a.compiled),evidence=None if a.evidence is None else load(a.evidence),evidence_pin=a.expect_evidence),indent=2,sort_keys=True))
if __name__=="__main__":main()
