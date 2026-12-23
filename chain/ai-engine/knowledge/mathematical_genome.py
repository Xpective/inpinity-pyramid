"""Mathematical companion to the existing unified private AI Genome.

The base manifest is fully replayed; selected mathematical certificates
are fully replayed separately. Preserve the existing manifest and
encrypted archive formats. No cross-store atomic capture claim.
"""
from pathlib import Path
from knowledge import mathematical_graph as graph,unified_genome as base,merkle,proofs

SCHEMA="inpinity.mathematical-genome-companion.v1"
def assemble(home,selection_file,selection_pin,base_root,base_pin):
    p=graph._scripts()
    verified=base.verify(base_root,base_pin)
    g=graph.run(home,selection_file,selection_pin)
    return bind(verified,g,selection_pin,base_pin)

def bind(verified,g,selection_pin,base_pin):
    p=graph._scripts()
    records=[[SCHEMA,"base-genome",base_pin,verified["merkle"]["root"]],
             [SCHEMA,"mathematical-graph",g["graph_sha256"],selection_pin]]
    records.extend([SCHEMA,"certificate",c["task_sha256"],c["certificate_sha256"],c["authority_sha256"],c["result_sha256"]] for c in g["body"]["certificates"])
    tree=merkle.Accumulator()
    for row in records:tree.append(row)
    body={"schema":SCHEMA,"genesis_root":p.ROOT,"base_manifest_sha256":base_pin,"base_merkle":verified["merkle"],
          "graph_sha256":g["graph_sha256"],"selection_sha256":selection_pin,"records":records,
          "merkle":{"algorithm":"sha256-ordered-v1","count":tree.count,"root":tree.root()},
          "base_replayed":True,"mathematical_certificates_recomputed":True,"base_manifest_modified":False,
          "cross_store_atomic_capture":False,"encrypted":False,"stored_on_chain":False,"full_ai_state":False,
          "model_weights_mutated":False,"production_authorized":False}
    return {"body":body,"companion_sha256":p.digest(body)}

def run(home,action,selection_file,selection_pin,base_root,base_pin,manifest,expected=None):
    p=graph._scripts();require=p.require
    require(action in ("build","verify"),"companion action")
    manifest=Path(manifest).absolute()
    require(manifest.parent.resolve()==manifest.parent and not manifest.resolve().is_relative_to(Path(base_root).resolve())
            and not manifest.resolve().is_relative_to((Path(home)/"mathematical-evidence").resolve()),"companion must remain outside source directories")
    result=assemble(home,selection_file,selection_pin,base_root,base_pin)
    if action=="build":
        require(expected is None,"build does not consume an expected companion pin")
        p.w.write_new(manifest,result)
    else:
        require(p.c.hexkey(expected) and result["companion_sha256"]==expected and p.w.read(manifest,512*1024)==result,"companion replay mismatch")
    body=result["body"]
    memberships=[]
    for i,row in enumerate(body["records"]):
        proof=proofs.prove(body["records"],i)
        require(proofs.verify(proof,body["merkle"]["root"]),"companion membership")
        memberships.append(proof)
    return {**result,"memberships":memberships}
