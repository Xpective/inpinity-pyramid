"""Local one-shot scheduler for public study candidates, not an AI daemon.

All chain observations and the keeper head are caller assertions. No network,
keys, broadcast, active learning, or mutable archive HEAD.
"""
from pathlib import Path
import re

from knowledge import continuity as c, continuity_pages as pages, continuity_index as idx

SCHEMA="inpinity.knowledge-scheduler.plan.v1"
WORK="inpinity.knowledge-scheduler.work.v1"
INTERVAL=100


def plan(*, network, genesis, observed_tip, archive_root, tail, keeper_window, keeper_record):
    if (not isinstance(network,str) or not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,95}",network)
            or not c.hash_ok(genesis) or type(observed_tip) is not int
            or not 0<=observed_tip<2**63 or type(keeper_window) is not int
            or not 0<=keeper_window<=observed_tip or keeper_window%INTERVAL
            or (keeper_window==0 and keeper_record!="")
            or (keeper_window>0 and not c.hash_ok(keeper_record))):
        raise ValueError("invalid observed identity or keeper head")
    # Require the window's successor to exist AND be historical relative
    # to the observed tip, as in the existing recovery scheduler.
    eligible=max(0,observed_tip-2)//INTERVAL*INTERVAL
    if keeper_window>eligible:
        raise ValueError("keeper observation ahead of eligible window")
    previous=None
    if tail:
        previous=pages.verify(Path(archive_root),tail)["tip"]
        if previous["chain_id"]!=network or previous["genesis_root"]!=genesis:
            raise ValueError("archive identity mismatch")
    archived=0 if previous is None else c.height(previous["window_end"])
    if archived>eligible:
        raise ValueError("archive window ahead of observation")
    target=0
    if keeper_window>archived:
        action="reconcile_archive"
    elif archived>keeper_window:
        action="prepare_existing"
        target=archived
    elif eligible>archived:
        action="capture_current"
        target=eligible
    else:
        action="idle"
    body={"schema":SCHEMA,"network":network,"genesis_root":genesis,
          "observed_tip":str(observed_tip),"latest_eligible":str(eligible),
          "next_eligible_tip":str(eligible+INTERVAL+2),
          "archive_tail_sha256":tail,"archive_window":str(archived),
          "archive_passport_sha256":"" if previous is None else previous["passport_sha256"],
          "keeper_window":str(keeper_window),"keeper_record_sha256":keeper_record,
          "action":action,"target_window":str(target),
          "missing_capture_windows":str(max(0,(target-archived)//INTERVAL-1)) if action=="capture_current" else "0",
          "missing_submission_windows":str(max(0,(target-keeper_window)//INTERVAL-1)) if action=="prepare_existing" else "0",
          "observations_authenticated":False,"automatic_execution":False,
          "historical_backfill":False,"stored_on_chain":False,"active_knowledge":False}
    return dict(body,plan_sha256=c.pin(SCHEMA,body))


def require_plan(expected,**kwargs):
    current=plan(**kwargs)
    if not c.hash_ok(expected) or current["plan_sha256"]!=expected:
        raise ValueError("stale or unexpected scheduler plan")
    return current


def capture(expected,*,raw,catalogue_pin,focus,slots,pattern,**kwargs):
    """Explicit capture of latest eligible window; never fabricate backfill."""
    p=require_plan(expected,**kwargs)
    if p["action"]!="capture_current":
        raise ValueError("capture not scheduled")
    root=Path(kwargs["archive_root"])
    tail=p["archive_tail_sha256"]
    previous=pages.verify(root,tail)["tip"] if tail else None
    content=c.build_content(raw,catalogue_pin,focus,slots,pattern)
    passport=c.receipt(p["network"],p["genesis_root"],p["target_window"],c.pin(c.CONTENT,content),previous)
    result=pages.append(root,[{"passport":passport,"content":content}],tail)
    return dict(result,plan_sha256=expected,observations_authenticated=False,
                historical_capture_verified=False,automatic_execution=False)


def prepare(expected,*,index_path,index_pin,**kwargs):
    """Prepare unsigned work only after independent archive replay and proof check."""
    p=require_plan(expected,**kwargs)
    if p["action"]!="prepare_existing":
        raise ValueError("submission preparation not scheduled")
    root=Path(kwargs["archive_root"])
    tail=p["archive_tail_sha256"]
    window=p["target_window"]
    archive=pages.verify(root,tail,window=window)
    bundle=idx.prove(Path(index_path),index_pin,window)
    report=idx.verify(bundle,index_pin,window)
    passport=archive["selected"]["passport"]
    manifest=bundle["manifest"]
    page=pages.page(root,tail)
    if (manifest["tail_page_sha256"]!=tail or manifest["chain_id"]!=p["network"]
            or manifest["genesis_root"]!=p["genesis_root"]
            or manifest["count"]!=archive["passports"]
            or manifest["last_window"]!=window
            or manifest["tip_passport_sha256"]!=passport["passport_sha256"]
            or report["passport_sha256"]!=passport["passport_sha256"]
            or report["content_sha256"]!=passport["content_sha256"]
            or report["page_sha256"]!=tail or page["passports"][-1]!=passport):
        raise ValueError("index and replayed archive differ")
    body={"schema":WORK,"plan_sha256":expected,"network":p["network"],"genesis_root":p["genesis_root"],
          "window_end":window,"expected_previous_record_sha256":p["keeper_record_sha256"],
          "index_sha256":index_pin,"proof":bundle,"passport_sha256":report["passport_sha256"],
          "content_sha256":report["content_sha256"],"archive_tail_sha256":tail,
          "semantic_replay_verified":True,"observations_authenticated":False,
          "authority_assigned":False,"signed":False,"broadcast":False,
          "stored_on_chain":False,"active_knowledge":False}
    return dict(body,work_sha256=c.pin(WORK,body))
