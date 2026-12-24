"""V16 evidence-only developer evolution, community service checks and patch review.
Host pins and economic identities must be authenticated outside this study.
No automatic publication, arbitrary code execution, authority change or payment.
"""
import argparse
import json
from pathlib import Path
from contract_community_library import _connection, _json, _id, _validate
from contract_community_intelligence import _revision
from contract_bundle_worker import run_restricted_cases
from contract_bundle_archive import recover
from contract_harmony import digest, pin, require

SCHEMA='inpinity.developer-evolution.study.v1'
MAX_RECORDS=4096
# Extend the existing skill tree by reference; do not assert proficiency.
SKILLS={
    'python-developer':'architect.interface_design',
    'solidity-developer':'architect.interface_design',
    'rust-developer':'architect.interface_design',
    'blockchain-architect':'architect.system_validation',
    'security-auditor':'guardian.threat_analysis',
    'contract-composer':'architect.interface_design',
    'economic-system-designer':'economist.risk_analysis',
}


def upgrade(path):
    with _connection(path,True) as c:
        require(c.execute('SELECT version FROM intelligence_version').fetchone()[0]==1,'V13 required')
        require(c.execute("SELECT 1 FROM sqlite_master WHERE name='knowledge_vector_version'").fetchone() is not None,'V14 required')
        c.execute('CREATE TABLE developer_evidence(task TEXT PRIMARY KEY, kind TEXT NOT NULL, publication TEXT NOT NULL REFERENCES revisions(pin), report_pin TEXT NOT NULL UNIQUE, doc TEXT NOT NULL)')


def _request(request,expected,kind):
    fields={'kind','nonce','publication','actor','reviewer','actor_group','reviewer_group','scope','identity_pin'}
    require(type(request) is dict and set(request)==fields and request['kind']==kind,'request fields')
    require(all(pin(request[k]) for k in ('nonce','publication','scope','identity_pin')) and pin(expected) and digest(request)==expected,'host request pin')
    require(all(_id(request[k]) for k in ('actor','reviewer','actor_group','reviewer_group')) and request['actor']!=request['reviewer'] and request['actor_group']!=request['reviewer_group'],'independent review required')
    return digest([SCHEMA,'task',request['nonce']])


def _save(path,request,task,details,eligible):
    body=dict(schema=SCHEMA,task=task,kind=request['kind'],publication=request['publication'],request=request,details=details,
              evidence_relative_pass=eligible,identity_verified=False,competence_certified=False,
              reward_authorized=False,payment_authorized=False,publication_authorized=False,execution_authorized=False)
    report=dict(body=body,report_pin=digest(body))
    with _connection(path,True) as c:
        _,d=_revision(c,request['publication'],True)
        require(d['publisher']!=request['reviewer'],'publisher cannot review own source')
        require(c.execute('SELECT COUNT(*) FROM developer_evidence').fetchone()[0]<MAX_RECORDS,'evidence capacity')
        require(c.execute('SELECT 1 FROM developer_evidence WHERE task=?',(task,)).fetchone() is None,'task already recorded')
        c.execute('INSERT INTO developer_evidence VALUES(?,?,?,?,?)',(task,request['kind'],request['publication'],report['report_pin'],_json(report)))
    return report


def _source(path,request,filename):
    require(type(filename) is str and filename.endswith('.py'),'restricted Python source required')
    with _connection(path) as c:
        _,d=_revision(c,request['publication'],True)
        require(filename in d['scripts'],'script missing')
        return d['scripts'][filename]


def review_compute(path,request,expected,filename,cases):
    """Reproduce a host-pinned exam or service request locally.
    A pass is not proof of AI authorship or work by an independent remote provider.
    """
    kind=request.get('kind') if type(request) is dict else None
    require(kind in ('skill-exam','compute-service'),'compute kind')
    task=_request(request,expected,kind)
    source=_source(path,request,filename)
    require(request['scope']==digest([SCHEMA,kind,filename,digest(source),cases]),'compute scope')
    results=run_restricted_cases(source,cases)
    return _save(path,request,task,dict(filename=filename,source_pin=digest(source),cases_pin=digest(cases),results=results,
        skill='python-developer' if kind=='skill-exam' else None,restricted_semantics_only=True,remote_work_proven=False),all(r['status']=='passed' for r in results))


def review_storage(path,request,expected,manifest,manifest_pin,roots):
    """Verify actual local bytes against the active public catalogue.
    Not proof of independent storage, duration, capacity or remote availability.
    """
    task=_request(request,expected,'storage-service')
    require(request['scope']==digest([SCHEMA,'storage-service',manifest_pin]),'storage scope')
    result=recover(path,manifest,manifest_pin,roots)
    require(result['publication']==request['publication'],'storage publication mismatch')
    return _save(path,request,task,dict(manifest_pin=manifest_pin,object_sha256=manifest['body']['object_sha256'],bytes=manifest['body']['bytes'],local_read_verified=True,remote_availability_proven=False),True)


def review_improvement(path,request,expected,filename,replacement,regression,fix_cases):
    """Test a draft change to one public script, never publish or patch the AI.
    Host selects regression and fix fixtures before review; all must pass after.
    At least one real value mismatch must be corrected, not an unsupported call.
    """
    task=_request(request,expected,'improvement')
    source=_source(path,request,filename)
    require(type(replacement) is str and source!=replacement,'changed script required')
    require(type(regression) is list and type(fix_cases) is list and 1<=len(regression)<=8 and 1<=len(fix_cases)<=8,'fixture bounds')
    require(request['scope']==digest([SCHEMA,'improvement',filename,digest(source),digest(replacement),regression,fix_cases]),'improvement scope')
    with _connection(path) as c:
        _,d=_revision(c,request['publication'],True)
    # Build exactly one next-version draft from the existing charter. Do not write it.
    draft=dict(d,revision=d['revision']+1,previous=request['publication'],scripts=dict(d['scripts'],**{filename:replacement}))
    draft_pin,_,_=_validate(draft)
    before=run_restricted_cases(source,regression+fix_cases)
    after=run_restricted_cases(replacement,regression+fix_cases)
    n=len(regression)
    eligible=(all(r['status']=='passed' for r in before[:n]) and
              all(r['status'] in ('passed','failed') for r in before[n:]) and
              any(r['status']=='failed' for r in before[n:]) and all(r['status']=='passed' for r in after))
    result=_save(path,request,task,dict(filename=filename,before_source=digest(source),after_source=digest(replacement),draft_pin=draft_pin,
        regression_pin=digest(regression),fix_pin=digest(fix_cases),before=before,after=after,protected_settings_unchanged=True,independent_release_review_required=True),eligible)
    return dict(result,draft=draft if eligible else None)


def skill_report(path,actor=None):
    """Read exact current evidence; never infer skill from wealth or a model claim."""
    require(actor is None or _id(actor),'skill actor scope')
    nodes={k:dict(id=k,parent=v,status='assessment-not-implemented',active_passes=0,stale_passes=0) for k,v in SKILLS.items()}
    nodes['python-developer']['status']='awaiting-restricted-exam'
    service={'compute-service':0,'storage-service':0,'improvement':0}
    with _connection(path) as c:
        rows=c.execute('SELECT * FROM developer_evidence ORDER BY task LIMIT ?',(MAX_RECORDS+1,)).fetchall()
        require(len(rows)<=MAX_RECORDS,'evidence capacity')
        pins=[]
        for row in rows:
            r=json.loads(row['doc']);b=r['body'];q=b['request']
            require(digest(b)==r['report_pin']==row['report_pin'] and b['task']==row['task']==_request(q,digest(q),row['kind']) and b['publication']==row['publication']==q['publication'] and b['kind']==row['kind'],'evidence integrity')
            publication,_=_revision(c,b['publication']);active=publication['current_active']==1
            if actor is not None and q['actor']!=actor:continue
            pins.append(r['report_pin'])
            if not b['evidence_relative_pass']:continue
            if b['kind']=='skill-exam':
                node=nodes['python-developer'];node['active_passes' if active else 'stale_passes']+=1
            elif active:service[b['kind']]+=1
    if nodes['python-developer']['active_passes']:nodes['python-developer']['status']='restricted-exam-evidence-pending-review'
    body=dict(schema=SCHEMA,actor=actor,scope='catalogue-inventory' if actor is None else 'declared-actor',nodes=list(nodes.values()),active_service_evidence=service,evidence_count=len(pins),evidence_root=digest(pins),
              model_authorship_verified=False,competence_certified=False,unlocked_skills=0,payment_authorized=False,execution_authorized=False)
    return dict(body=body,report_pin=digest(body))


def main():
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('command',choices=['upgrade','skills']);parser.add_argument('database',type=Path);parser.add_argument('--actor');a=parser.parse_args()
    if a.command=='upgrade':upgrade(a.database);result={'installed':True,'payment_authorized':False}
    else:result=skill_report(a.database,a.actor)
    print(json.dumps(result,indent=2))

if __name__=='__main__':main()
