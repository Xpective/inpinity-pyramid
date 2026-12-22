"""Unified, private manifest for separately captured verified components.

Fixed slots, detached pins, full component replay. A shared manifest
does not establish that its inputs were captured at the same instant.
"""
import json
from pathlib import Path
import shutil

from knowledge import (active_snapshot as lesson, memory_snapshot as memory,
                       visual_snapshot as visual, dictionary_snapshot as dictionary,
                       model_snapshot as model, genome_recovery as historical,
                       continuity as c, merkle, proofs)

SCHEMA="inpinity.unified-private-genome.manifest.v1"
MAX_MANIFEST=128*1024
REQUIRED=("dictionary","lessons","memory","models","visual")
OPTIONAL=("historical-genome-v3",)
ORDER=("dictionary","lessons","memory","visual","models","historical-genome-v3")
SLOTS={"dictionary":"dictionary","lessons":"lessons.json","memory":"memory.json",
       "visual":"visual.json","models":"models.json","historical-genome-v3":"historical-genome-v3.json"}
FIELDS={"dictionary":{"pin"},"lessons":{"pin","head"},"memory":{"pin","checkpoint"},
        "visual":{"pin"},"models":{"pin"},"historical-genome-v3":{"pin","genome"}}
OPEN=("coordinated-cross-store-capture","historical-pdf-source-pages",
      "other-evidence-artifact-dependencies","original-image-rasters",
      "external-neural-model-weights","complete-runtime-environment",
      "private-encryption","native-commitment-admission","live-activation")


def require(ok,message):
    if not ok:
        raise ValueError(message)


def selection(value):
    require(isinstance(value,dict) and set(REQUIRED)<=set(value)<=set(REQUIRED+OPTIONAL),
            "five required components and optional historical Genome V3")
    for kind,row in value.items():
        require(isinstance(row,dict) and set(row)==FIELDS[kind] and
                all(c.hash_ok(pin) for pin in row.values()),"invalid component pins: "+kind)
    return value


def root_path(root):
    root=Path(root)
    require(root.is_dir() and not root.is_symlink(),"existing private component directory required")
    return root


def slot(root,kind):
    path=root/SLOTS[kind]
    require(not path.is_symlink() and (path.is_dir() if kind=="dictionary" else path.is_file()),
            "missing or unsafe component: "+kind)
    return path


def replay(root,pins,destination=None):
    """Run original verifiers or their verifying restore operations."""
    root=root_path(root);pins=selection(pins);coverage={}
    for kind in ORDER:
        if kind not in pins:
            continue
        row=pins[kind];pin=row["pin"];path=slot(root,kind)
        target=destination/kind if destination is not None else None
        if kind=="dictionary":
            r=dictionary.verify(path,pin,target)
            coverage[kind]={"sources":r["sources"],
                "accepted":r["state"]["dictionary_entries"]["count"],
                "rejected":r["state"]["dictionary_rejections"]["count"]}
            continue
        snap=lesson.read(path) if kind!="historical-genome-v3" else historical.read_json(path,historical.MAX_ARCHIVE)
        if kind=="lessons":
            r=(lesson.review(lesson.verify(snap,pin,row["head"])) if target is None
               else lesson.restore(snap,pin,row["head"],target))
            coverage[kind]={"version":r["state"]["version"],"conflicts":r["state"]["conflicts"]}
        elif kind=="memory":
            r=(memory.review(memory.verify(snap,pin,row["checkpoint"])) if target is None
               else memory.restore(snap,pin,row["checkpoint"],target))
            coverage[kind]={"records":r["checkpoint"]["count"],"recall_artifacts":r["recall_artifact_count"],
                            "unresolved_other_records":r["unresolved_other_records"]}
        elif kind=="visual":
            r=(visual.review(visual.verify(snap,pin)) if target is None else visual.restore(snap,pin,target))
            coverage[kind]={"server_included":r["server_derived"] is not None,
                            "browser_examples":r["browser_examples"]}
        elif kind=="models":
            dp=pins["dictionary"]["pin"];package=slot(root,"dictionary")
            r=(model.review(model.verify(snap,pin,package,dp)) if target is None
               else model.restore(snap,pin,package,dp,target))
            coverage[kind]={"reports":r["model_count"],"baselines":r["baseline_count"],
                            "evolved":r["evolved_count"],"languages":r["languages"]}
        else:
            if target is None:
                verified=historical.verify(snap,pin,row["genome"])
                count=len(verified["artifacts"])
            else:
                r=historical.restore(snap,pin,row["genome"],target);count=r["restored_artifacts"]
            coverage[kind]={"selected_artifacts":count}
    return coverage


def assemble(pins,coverage):
    selection(pins)
    require(set(coverage)==set(pins),"component coverage mismatch")
    records=[]
    for kind in sorted(pins):
        dependencies={"dictionary":pins["dictionary"]["pin"]} if kind=="models" else {}
        records.append([SCHEMA,kind,pins[kind],dependencies,coverage[kind]])
    acc=merkle.Accumulator()
    for r in records:acc.append(r)
    unresolved=list(OPEN)
    if "historical-genome-v3" not in pins:unresolved.append("selected-historical-genome-v3")
    return {"schema":SCHEMA,"classification":"private-selected-components",
            "selection":pins,"records":records,"merkle":{"algorithm":"sha256-ordered-v1",
                        "count":acc.count,"root":acc.root()},
            "unresolved":unresolved,"selected_components_verified":True,
            "cross_store_atomic_capture":False,"full_ai_state":False,
            "encrypted":False,"stored_on_chain":False,"live_activation":False}


def pin(body):
    return c.pin(SCHEMA,body)


def read_small(path):
    require(path.is_file() and not path.is_symlink(),"missing manifest or selection")
    with path.open("rb") as stream:raw=stream.read(MAX_MANIFEST+1)
    require(0<len(raw)<=MAX_MANIFEST,"manifest byte budget")
    return json.loads(raw,object_pairs_hook=lesson.unique),raw


def read_manifest(root,expected):
    require(c.hash_ok(expected),"detached manifest pin required")
    body,raw=read_small(root/"manifest.json")
    require(isinstance(body,dict) and c.canonical(body)==raw and body.get("schema")==SCHEMA
            and pin(body)==expected,"manifest encoding or pin mismatch")
    selection(body["selection"])
    return body


def review(body):
    return {"schema":SCHEMA+".review","manifest_sha256":pin(body),
            "merkle":body["merkle"],"components":{r[1]:r[4] for r in body["records"]},
            "unresolved":body["unresolved"],"selected_components_verified":True,
            "cross_store_atomic_capture":False,"full_ai_state":False,
            "encrypted":False,"stored_on_chain":False,"live_activation":False}


def build(root,pins):
    root=root_path(root);selection(pins)
    require(not (root/"manifest.json").exists() and not (root/"manifest.json").is_symlink(),
            "manifest already exists; choose a fresh component directory")
    body=assemble(pins,replay(root,pins))
    require(len(c.canonical(body))<=MAX_MANIFEST,"manifest byte budget")
    lesson.write_new(root/"manifest.json",body)
    return review(body)


def verify(root,expected,destination=None):
    root=root_path(root);body=read_manifest(root,expected)
    def check(target):
        rebuilt=assemble(body["selection"],replay(root,body["selection"],target))
        require(c.canonical(rebuilt)==c.canonical(body),"unified manifest replay mismatch")
        return review(rebuilt)
    if destination is None:
        return check(None)
    dest=Path(destination)
    require(not dest.resolve().is_relative_to(root.resolve()),"restore must be outside source package")
    dest.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        result=check(dest)
        lesson.write_new(dest/"RECOVERY_VERIFIED.json",result)
        return result
    except BaseException:
        shutil.rmtree(dest)
        raise


def component_proof(root,expected,kind):
    # A proof generated from a pinned manifest alone establishes only
    # membership of a declared row, not that any payload is available.
    body=read_manifest(root_path(root),expected)
    rows=body["records"];keys=[r[1] for r in rows]
    require(kind in keys and len(keys)==len(set(keys)),"component not uniquely selected")
    proof=proofs.prove(rows,keys.index(kind))
    require(proofs.verify(proof,body["merkle"]["root"]),"manifest tree mismatch")
    return {"manifest_sha256":expected,"proof":proof,
            "declared_component_membership_verified":True,
            "payload_replay_verified":False,"stored_on_chain":False}
