"""Explicit local mathematical evidence admission and reverified lookup.

Separate typed evidence in the existing AI home, not lexical lessons or
model weights. No automatic registration, reward or consensus action.
"""
import sys
from pathlib import Path

def run(home,action,task_file,task_pin,authority_file,authority_pin,certificate_file,certificate_pin,sources_file=None,confirm=False):
    scripts=str(Path(__file__).resolve().parents[2]/"scripts")
    if scripts not in sys.path:sys.path.insert(0,scripts)
    import research_protocol as p
    from block_evidence import digest,require
    w=p.w
    require(action in ("admit","read") and p.c.hexkey(task_pin) and p.c.hexkey(certificate_pin),"knowledge admission identity")
    t=w.read(task_file,65536);a=w.read(authority_file,65536)
    sources=None if sources_file is None else w.read(sources_file,65536)
    home=Path(home).absolute()
    w.folder(home)
    directory=home/"mathematical-evidence"
    target=directory/(task_pin+".json")
    if action=="admit":
        require(confirm is True and certificate_file is not None,"explicit admission confirmation and certificate required")
        cert=w.read(certificate_file,p.MAX_REPORT)
    else:
        require(confirm is False and certificate_file is None,"lookup reads stored certificate only")
        w.folder(directory);cert=w.read(target,p.MAX_REPORT)
    require(cert["certificate_sha256"]==certificate_pin and digest(cert["body"])==certificate_pin,"certificate pin mismatch")
    p.verify_certificate(cert,t,task_pin,a,authority_pin,sources)
    if action=="admit":
        directory.mkdir(mode=0o700,exist_ok=True);w.folder(directory)
        w.write_new(target,cert)
    return {"kind":"inpinity-mathematical-evidence-context.v1","task_sha256":task_pin,
            "certificate_sha256":certificate_pin,"verified_result":cert["body"]["result"],
            "reviewer_keys":cert["body"]["reviewer_keys"],"local_evidence_admitted":True,
            "evidence_written":action=="admit","model_weights_mutated":False,"lexical_lessons_mutated":False,
            "automatic_learning":False,"economic_rights":False,"consensus_mutated":False,"production_authorized":False}
