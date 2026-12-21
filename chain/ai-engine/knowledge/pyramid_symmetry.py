"""Read-only, independent row observation for AI research."""
import hashlib
import http.client
import json

from pyramid_language import load_genesis, row_pair

ROOT = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"


def observe(pi, phi, row):
    if type(row) is not int or not 1 <= row <= 1000:
        raise ValueError("invalid row")
    p, f = row_pair(pi, phi, row)
    if not all(s.isascii() and s.isdigit() for s in (p, f)):
        raise ValueError("invalid digits")
    return dict(row=row, pi=p, phi=f,
                pi_mirror_left=[i+1 for i in range(row-1) if p[i]==p[-i-1]],
                phi_mirror_left=[i+1 for i in range(row-1) if f[i]==f[-i-1]],
                pi_phi_matches=[i+1 for i,(a,b) in enumerate(zip(p,f)) if a==b],
                fingerprint=hashlib.sha256(f"inpinity.symmetry.row.v1\n{row}\n{p}\n{f}".encode("ascii")).hexdigest())


def compare(doc, expected):
    if (doc.get("schema")!="inpinity.pyramid.symmetry.v1" or doc.get("genesis_root")!=ROOT
        or doc.get("genesis_slots")!=1000000 or doc.get("classification")!="deterministic_observation"
        or doc.get("result")!=expected):
        raise ValueError("node and artifact observation differ")
    return dict(kind="inpinity-symmetry-observation", observation=expected,
                artifact_node_match=True, hypothesis_status="not_evaluated",
                learning_mutated=False, consensus_mutated=False, reward_reserved=False,
                trust="local manifest checksums and pinned node root; not an independent row Merkle proof")


def run(row):
    expected=observe(*load_genesis(),row)
    conn=http.client.HTTPConnection("127.0.0.1",1317,timeout=20)
    try:
        conn.request("GET",f"/inpinity/pyramid/v1/symmetry?row={row}")
        res=conn.getresponse()
        raw=res.read(128*1024+1)
        if res.status!=200 or len(raw)>128*1024:
            raise ValueError("local symmetry endpoint unavailable")
        return compare(json.loads(raw),expected)
    finally:
        conn.close()
