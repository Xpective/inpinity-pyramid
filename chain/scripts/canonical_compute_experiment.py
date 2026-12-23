"""Bounded larger-precision arithmetic rehearsal, separate from the registry.
Partition Chudnovsky terms, combine in order, and compare the resulting
exact interval with mpmath. Hash intermediate triples for diagnostics,
not resumable trusted checkpoints. No registry/Genesis writes.
"""
import argparse,json
import gmpy2 as g
import canonical_digits as d
from block_evidence import ROOT,require,digest
import pyramid_range_study as r

MAX_EXPERIMENT_DIGITS=2_000_000

def partitioned(n,batch=4096):
    chunks=[]
    def record(a,b,triple):
        chunks.append({"first_term":a,"end_term_exclusive":b,
                       "p_sha256":r.sha(g.to_binary(triple[0])),
                       "q_sha256":r.sha(g.to_binary(triple[1])),
                       "t_sha256":r.sha(g.to_binary(triple[2]))})
    pi,phi=d._integer_prefix(n,MAX_EXPERIMENT_DIGITS,batch,record)
    other_pi,other_phi=d._mpmath_prefix(n,MAX_EXPERIMENT_DIGITS)
    require(pi==other_pi and phi==other_phi,"partitioned arithmetic disagreement")
    return pi,phi,chunks

def experiment(n,batch=4096):
    require(type(n) is int and d.MAX_DIGITS<n<=MAX_EXPERIMENT_DIGITS,"experimental precision")
    pi,phi,chunks=partitioned(n,batch)
    artifacts=r.merkle.load_genesis_artifacts(r.merkle.DEFAULT_GENESIS_DIR)
    require(r.merkle.compute_genesis_root(artifacts).hex()==ROOT,"original Genesis root")
    require(pi[:len(artifacts.pi_digits)]==artifacts.pi_digits and phi[:len(artifacts.phi_digits)]==artifacts.phi_digits,"canonical prefix mismatch")
    body={"schema":"inpinity.partitioned-constant-experiment.v1","genesis_root":ROOT,"decimal_digits":n,
          "pi_sha256":r.sha(pi),"phi_sha256":r.sha(phi),"term_partitions":chunks,
          "integer_interval_agreement":True,"separate_implementation_agreement":True,
          "registry_limit_changed":False,"resumable_checkpoint":False,"onchain_registered":False,
          "production_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--digits",type=int,required=True)
    p.add_argument("--batch-terms",type=int,default=4096)
    a=p.parse_args()
    print(json.dumps(experiment(a.digits,a.batch_terms),indent=2,sort_keys=True))
