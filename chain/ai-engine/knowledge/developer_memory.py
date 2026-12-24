"""Read-only developer extension of the five-layer AI Memory Pyramid.
No duplicate ledger or promotion to truth. Source text remains untrusted.
"""
from pathlib import Path
import sys
sys.path.insert(0,str(Path(__file__).resolve().parents[2]/'scripts'))
from contract_community_knowledge import retrieve
from contract_harmony import digest, require

SCHEMA='inpinity.developer-memory-pyramid.study.v1'


def build(database,query,limit=5):
    result=retrieve(database,query,limit)
    groups={k:[] for k in ('raw_sources','experiences','long_term_memory','insights','dna')}
    for hit in result['contexts']:
        c=hit['source'];p=c['publication_pin'];doc=c['document']
        groups['raw_sources'].append(dict(publication=p,scripts={k:digest(v) for k,v in sorted(doc['scripts'].items())}))
        groups['experiences'].extend(dict(publication=p,lesson_pin=l['lesson_pin']) for l in c['lessons'])
        groups['long_term_memory'].append(dict(publication=p,score=hit['score'],dependencies=c['dependency_genome']))
        groups['insights'].extend(dict(publication=p,lesson_pin=l['lesson_pin'],outcome=l['lesson']['outcome']) for l in c['lessons'])
        groups['dna'].append(dict(publication=p,**c['dna']))
    body=dict(schema=SCHEMA,catalog_pin=result['catalog_pin'],catalog_size=result['catalog_size'],query=query,
              layers={k:dict(count=len(v),root=digest([SCHEMA,k,v]),records=v) for k,v in groups.items()},
              contexts=result['contexts'],omitted_for_budget=result['omitted_for_budget'],
              trust='untrusted-source-data',truth_promoted=False,model_trained=False,execution_authorized=False)
    return dict(body=body,report_pin=digest(body))


def alongside_existing(core,graph,database,query,limit=5):
    """Real repo entry point; retain independent existing lesson/link report.
    The two snapshots are not atomic and neither is promoted to truth.
    """
    from knowledge import memory_pyramid
    native=memory_pyramid.build(core,graph)
    developer=build(database,query,limit)
    require(native['kind']=='inpinity-memory-pyramid','unexpected native report')
    body=dict(native=native,developer=developer,atomic_snapshot=False,truth_promoted=False)
    return dict(body=body,report_pin=digest(body))
