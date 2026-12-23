"""Measured local workload, not a consensus or registry operation."""
import argparse,json,platform,tempfile,time,resource,sys
from pathlib import Path
import canonical_work as w
from block_evidence import digest,require

def run(digits=2_000_000,batch=4096,workers=2):
    require(type(digits) is int and 3<=digits<=w.MAX_DIGITS,"benchmark digit budget")
    require(type(workers) is int and 1<=workers<=4,"worker budget")
    started=time.perf_counter()
    with tempfile.TemporaryDirectory(prefix="inpinity-constant-benchmark-") as tmp:
        job=Path(tmp).resolve()/"job";pin=w.initialize(job,digits,batch)
        first=time.perf_counter()
        progress=w.resume(job,pin,1,1)
        initial=time.perf_counter()
        # Explicit interruption boundary: persisted file, reopen via plan pin,
        # then finish only missing parts in subsequent worker calls.
        first_bytes=(job/w.part_name(0)).read_bytes()
        passes=0
        while not progress["complete"]:
            progress=w.resume(job,pin,32,workers);passes+=1
        require((job/w.part_name(0)).read_bytes()==first_bytes,"first checkpoint changed")
        assembled=time.perf_counter()
        result=w.finalize(job,pin)
        finished=time.perf_counter()
        require(result["body"]["all_parts_recomputed"] and result["body"]["separate_implementation_agreement"],"benchmark arithmetic")
        if digits>=1000000:require(result["body"]["genesis_prefix_checked"],"benchmark Genesis")
        body={"schema":"inpinity.constant-work-benchmark.v1","arithmetic":result,
              "workers_configured":workers,"resume_passes":passes,"parts":progress["total"],
              "storage_bytes":sum(p.stat().st_size for p in job.iterdir()),
              "wall_seconds":{"initialize":round(first-started,6),"first_part":round(initial-first,6),
                              "resume":round(assembled-initial,6),"final_recomputation":round(finished-assembled,6),
                              "total":round(finished-started,6)},
              "parent_max_rss_native_units":resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,
              "rss_unit":"bytes" if sys.platform=="darwin" else "KiB on Linux",
              "platform":platform.system(),"machine":platform.machine(),
              "python":platform.python_version(),"speedup_established":False,
              "registry_limit_changed":False,"onchain_registered":False,"production_authorized":False}
        return {"body":body,"report_sha256":digest(body)}
if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--digits",type=int,default=2000000);p.add_argument("--batch",type=int,default=4096);p.add_argument("--workers",type=int,default=2)
    a=p.parse_args();print(json.dumps(run(a.digits,a.batch,a.workers),indent=2,sort_keys=True))
