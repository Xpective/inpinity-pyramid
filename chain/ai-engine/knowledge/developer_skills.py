"""Read-only companion to the original AIC skill tree. No unlocks or authority."""
from pathlib import Path
import sys
sys.path.insert(0,str(Path(__file__).resolve().parents[2]/'scripts'))
from contract_developer_evolution import skill_report
from contract_harmony import digest,require


def alongside_existing(core,database,actor):
    from knowledge import skill_tree
    native=skill_tree.build(core)
    developer=skill_report(database,actor)
    parents={node['id'] for node in native['nodes']}
    require(all(node['parent'] in parents for node in developer['body']['nodes']),'native skill dependency mismatch')
    body=dict(native=native,developer=developer,atomic_snapshot=False,competence_certified=False,unlocked_skills=0,authorization='none')
    return dict(body=body,report_pin=digest(body))
