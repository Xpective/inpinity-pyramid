"""Explicit local mathematical research context; no training or ledger writes."""
import sys
from pathlib import Path

def run(job,pin,roster,roster_pin,archive,assignment=None,assignment_pin=None,history=None,head=None):
    scripts=str(Path(__file__).resolve().parents[2]/"scripts")
    if scripts not in sys.path:sys.path.insert(0,scripts)
    extra=(assignment,assignment_pin,history,head)
    if any(v is not None for v in extra):
        if any(v is None for v in extra):raise ValueError("all pinned research history inputs required")
        import research_history as r
        j,reg,a=r.inputs(job,pin,roster,roster_pin,assignment,assignment_pin)
        report=r.context(j,reg,a,archive.absolute(),history.absolute(),head)
        return {"kind":"inpinity-mathematical-contribution-context.v2","evidence":report,
                "learning_mutated":False,"reward_reserved":False,"economic_rights":False,"consensus_mutated":False,"production_authorized":False}
    import canonical_contributions as c
    report=c.review(job.absolute(),pin,roster,roster_pin,archive.absolute())
    b=report["body"]
    return {"kind":"inpinity-mathematical-contribution-context.v1","evidence":report,
            "interpretation":{"target_decimal_digits":b["target_digits"],"intervals_reviewed":b["reviewed_intervals"],
                              "intervals_total":b["total_intervals"],"all_intervals_covered":b["all_intervals_covered"],
                              "final_prefix_verified":False,"attribution":"registered key possession only"},
            "learning_mutated":False,"reward_reserved":False,"economic_rights":False,"consensus_mutated":False,"production_authorized":False}
