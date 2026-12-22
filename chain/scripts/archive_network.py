"""Reconstruct a pinned export across partial local replicas, never modify sources."""
import json
import base64
from pathlib import Path
import tempfile
import re
from block_evidence import require,digest
import recovery_witness as w
from native_migration_inventory import unique

def raw_cid(sha):
    require(type(sha) is str and re.fullmatch("[a-f0-9]{64}",sha),"raw SHA256")
    # CIDv1 (version 1, raw codec 0x55, sha2-256 0x12, length 0x20),
    # canonical lowercase base32 multibase. Not a UnixFS CID.
    return "b"+base64.b32encode(bytes((1,0x55,0x12,0x20))+bytes.fromhex(sha)).decode("ascii").lower().rstrip("=")

def reconstruct(paths,expected):
    require(type(paths) is list and 2<=len(paths)<=8 and len({p.resolve() for p in paths})==len(paths),"replica paths")
    require(type(expected) is str and re.fullmatch("[a-f0-9]{64}",expected),"manifest pin")
    manifests=[];eligible=[]
    for p in paths:
        try:
            require(p.is_dir() and not p.is_symlink(),"replica directory")
            eligible.append(p)
            raw=w.read(p/"manifest.json",65536)
            require(w.sha(raw)==expected,"manifest pin")
            manifests.append((p,raw))
        except (ValueError,OSError):continue
    require(manifests,"no pinned manifest")
    raw=manifests[0][1]
    require(all(v==raw for _,v in manifests),"manifest divergence")
    m=json.loads(raw,object_pairs_hook=unique)
    parts=m["chunks"]
    require(m["schema"]=="inpinity.recovery.v1" and 1<=len(parts)<=w.LIMIT//w.CHUNK+1,"manifest format")
    counts=[0]*len(paths);selected=[]
    with tempfile.TemporaryDirectory() as tmp:
        target=Path(tmp);(target/"manifest.json").write_bytes(raw)
        for i,spec in enumerate(parts):
            name=f"{i:04d}.part";piece=None
            require(type(spec["bytes"]) is int and 0<spec["bytes"]<=w.CHUNK,"fragment size")
            # A fragment is authenticated by the pinned manifest, not by
            # the availability of a manifest copy on its own replica.
            for p in eligible:
                try:
                    candidate=w.read(p/name,w.CHUNK)
                    require(len(candidate)==spec["bytes"] and w.sha(candidate)==spec["sha256"],"bad fragment")
                except (ValueError,OSError):continue
                idx=paths.index(p);counts[idx]+=1
                if piece is None:piece=candidate;selected.append(idx)
            require(piece is not None,"fragment unavailable")
            (target/name).write_bytes(piece)
        export=w.recover(target,expected)
    return export,{"schema":"inpinity.archive-network.study.v1","manifest_sha256":expected,"chunks":len(parts),
                   "valid_chunks_per_replica":counts,"selected_replica_indices":selected,
                   "pinned_manifest_replica_indices":[paths.index(p) for p,_ in manifests],
                   "export_sha256":w.sha(export),"pyramid_identity":w.identity(export),
                   "manifest_raw_cid_candidate":raw_cid(expected),
                   "fragment_raw_cid_candidates":[raw_cid(spec["sha256"]) for spec in parts],
                   "ipfs_pinned":False,
                   "bytes_reconstructed":True,"independent_providers_authenticated":False,
                   "state_sync_verified":False,"app_hash_recovered":False,"reward_authorized":False}

def review_bounties(report,expected,budget,per_chunk):
    require(type(budget) is int and 0<=budget<2**256 and type(per_chunk) is int and 0<=per_chunk<2**256,"budget")
    # Unique selected fragments only; not a storage-duration or provider proof.
    require(digest(report)==expected and report["schema"]=="inpinity.archive-network.study.v1" and report["bytes_reconstructed"] is True,"report pin")
    n=report["chunks"];selected=report["selected_replica_indices"];counts=report["valid_chunks_per_replica"]
    require(type(n) is int and 1<=n<=w.LIMIT//w.CHUNK+1 and type(selected) is list and len(selected)==n
            and type(counts) is list and 2<=len(counts)<=8
            and all(type(c) is int and 0<=c<=n for c in counts)
            and all(type(idx) is int and 0<=idx<len(counts) for idx in selected)
            and all(selected.count(i)<=c for i,c in enumerate(counts)),"fragment accounting")
    awards=[];remaining=budget
    for idx in report["selected_replica_indices"]:
        amount=min(remaining,per_chunk);remaining-=amount
        awards.append({"replica_index":idx,"candidate_units":str(amount)})
    return {"awards":awards,"remaining":str(remaining),"report_sha256":digest(report),
            "synthetic_only":True,"payment_authorized":False}
