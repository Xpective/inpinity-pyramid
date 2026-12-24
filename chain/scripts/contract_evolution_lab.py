"""V17 University, redundant local task scheduling and controlled branch comparison.
All host pins, identities and timestamps are declarations. No remote work proof,
autonomous training, release, consensus change, economic authority or payments.
"""
import json
from contract_community_library import _connection,_json,_id,_int
from contract_community_intelligence import _revision
from contract_bundle_worker import run_restricted_cases
from contract_harmony import digest,pin,require

SCHEMA='inpinity.evolution-lab.study.v1'
MAX=4096


def upgrade(path):
    with _connection(path,True) as c:
        require(c.execute("SELECT 1 FROM sqlite_master WHERE name='developer_evidence'").fetchone() is not None,'V16 required')
        c.execute('CREATE TABLE university_exam(id TEXT PRIMARY KEY,doc TEXT NOT NULL,candidate TEXT,grade TEXT)')
        c.execute('CREATE TABLE compute_task(id TEXT PRIMARY KEY,doc TEXT NOT NULL,scope TEXT NOT NULL UNIQUE)')
        c.execute('CREATE TABLE compute_assignment(task TEXT REFERENCES compute_task(id),slot INTEGER,doc TEXT NOT NULL,result TEXT,PRIMARY KEY(task,slot))')


def _pinned(doc,expected,fields):
    require(type(doc) is dict and set(doc)==set(fields) and pin(expected) and digest(doc)==expected,'host pin or fields')


def _cap(c,table):
    require(c.execute('SELECT COUNT(*) FROM '+table).fetchone()[0]<MAX,'fixture capacity')


def _source(c,publication,filename):
    _,d=_revision(c,publication,True);require(type(filename) is str and filename.endswith('.py') and filename in d['scripts'],'active Python source required');return d['scripts'][filename]


def register_exam(path,doc,expected):
    _pinned(doc,expected,['nonce','publication','filename','actor','examiner','actor_group','examiner_group','challenge','expires'])
    require(all(pin(doc[k]) for k in ('nonce','publication','challenge')) and all(_id(doc[k]) for k in ('actor','examiner','actor_group','examiner_group')) and doc['actor']!=doc['examiner'] and doc['actor_group']!=doc['examiner_group'] and _int(doc['expires'],1),'exam identity')
    exam=digest([SCHEMA,'exam',doc['nonce']])
    with _connection(path,True) as c:
        _source(c,doc['publication'],doc['filename']);_cap(c,'university_exam')
        require(c.execute('SELECT 1 FROM university_exam WHERE id=?',(exam,)).fetchone() is None,'duplicate exam')
        c.execute('INSERT INTO university_exam VALUES(?,?,NULL,NULL)',(exam,_json(doc)))
    return exam


def _exam(c,exam,expected,now):
    r=c.execute('SELECT * FROM university_exam WHERE id=?',(exam,)).fetchone();require(r is not None,'unknown exam')
    d=json.loads(r['doc']);require(digest(d)==expected and exam==digest([SCHEMA,'exam',d['nonce']]) and _int(now) and now<=d['expires'],'exam pin or expiry')
    _source(c,d['publication'],d['filename']);return r,d


def submit_exam(path,exam,expected,submission,submission_pin,now):
    _pinned(submission,submission_pin,['exam','actor','candidate_pin']);require(submission['exam']==exam and pin(submission['candidate_pin']),'candidate submission')
    with _connection(path,True) as c:
        r,d=_exam(c,exam,expected,now);require(submission['actor']==d['actor'] and r['candidate'] is None and r['grade'] is None,'exam already submitted or wrong actor')
        c.execute('UPDATE university_exam SET candidate=? WHERE id=?',(_json(submission),exam))


def grade_exam(path,exam,expected,submission_pin,candidate,salt,cases,now):
    require(type(candidate) is str and pin(salt),'exam reveal')
    with _connection(path,True) as c:
        r,d=_exam(c,exam,expected,now)
        require(r['candidate'] is not None and r['grade'] is None,'candidate missing or graded')
        submission=json.loads(r['candidate']);_pinned(submission,submission_pin,['exam','actor','candidate_pin'])
        require(submission['exam']==exam and submission['actor']==d['actor'] and submission['candidate_pin']==digest(candidate),'candidate commitment mismatch')
        require(d['challenge']==digest([SCHEMA,'holdout',salt,cases]),'challenge commitment mismatch')
        results=run_restricted_cases(candidate,cases)
        body=dict(exam=exam,actor=d['actor'],candidate_pin=digest(candidate),challenge=d['challenge'],results=results,passed=all(x['status']=='passed' for x in results),competence_certified=False,reward_authorized=False)
        report=dict(body=body,report_pin=digest(body));c.execute('UPDATE university_exam SET grade=? WHERE id=?',(_json(report),exam));return report


def schedule(path,doc,expected):
    _pinned(doc,expected,['publication','filename','cases_pin','capability','reviewer_group','expires','nonce'])
    require(all(pin(doc[k]) for k in ('publication','cases_pin','nonce')) and doc['capability']=='restricted-python' and _id(doc['reviewer_group']) and _int(doc['expires'],1),'task fields')
    task=digest([SCHEMA,'task',doc['nonce']]);scope=digest([SCHEMA,'compute-scope',doc['publication'],doc['filename'],doc['cases_pin']])
    with _connection(path,True) as c:
        _source(c,doc['publication'],doc['filename']);_cap(c,'compute_task')
        require(c.execute('SELECT 1 FROM compute_task WHERE id=? OR scope=?',(task,scope)).fetchone() is None,'duplicate task or scope')
        c.execute('INSERT INTO compute_task VALUES(?,?,?)',(task,_json(doc),scope))
    return task


def _task(c,task,expected,now):
    r=c.execute('SELECT * FROM compute_task WHERE id=?',(task,)).fetchone();require(r is not None,'unknown task');d=json.loads(r['doc'])
    require(digest(d)==expected and task==digest([SCHEMA,'task',d['nonce']]) and r['scope']==digest([SCHEMA,'compute-scope',d['publication'],d['filename'],d['cases_pin']]) and _int(now) and now<=d['expires'],'task pin or expiry')
    return d,_source(c,d['publication'],d['filename'])


def assign(path,task,expected,workers,workers_pin,now):
    """Deterministic selection from a host-pinned capability/availability snapshot.
    Exactly two distinct economic groups, not reviewer; no worker can self-assign.
    """
    require(type(workers) is list and 2<=len(workers)<=256 and pin(workers_pin) and digest(workers)==workers_pin,'worker snapshot')
    seen=set()
    for w in workers:
        require(type(w) is dict and set(w)=={'id','group','capability','available','reliability'} and _id(w['id']) and _id(w['group']) and w['id'] not in seen and type(w['available']) is bool and type(w['reliability']) is int and 0<=w['reliability']<=100,'worker fields');seen.add(w['id'])
    with _connection(path,True) as c:
        d,_=_task(c,task,expected,now);require(c.execute('SELECT 1 FROM compute_assignment WHERE task=?',(task,)).fetchone() is None,'already assigned')
        selected=[];groups={d['reviewer_group']}
        for w in sorted(workers,key=lambda w:(-w['reliability'],w['id'])):
            if w['available'] and w['capability']==d['capability'] and w['group'] not in groups:
                selected.append(w);groups.add(w['group'])
            if len(selected)==2:break
        require(len(selected)==2,'insufficient independent workers')
        for i,w in enumerate(selected):c.execute('INSERT INTO compute_assignment VALUES(?,?,?,NULL)',(task,i,_json(dict(worker=w,workers_pin=workers_pin))))
        return [w['id'] for w in selected]


def submit_compute(path,task,expected,claim,claim_pin,cases,now):
    _pinned(claim,claim_pin,['task','worker','results']);require(claim['task']==task and _id(claim['worker']),'claim identity')
    with _connection(path,True) as c:
        d,source=_task(c,task,expected,now);require(digest(cases)==d['cases_pin'],'task cases mismatch')
        rows=c.execute('SELECT * FROM compute_assignment WHERE task=? ORDER BY slot',(task,)).fetchall();require(len(rows)==2,'not assigned')
        matches=[r for r in rows if json.loads(r['doc'])['worker']['id']==claim['worker']];require(len(matches)==1 and matches[0]['result'] is None,'unexpected or duplicate worker result')
        actual=run_restricted_cases(source,cases);require(digest(claim['results'])==digest(actual),'result does not match local reproduction')
        c.execute('UPDATE compute_assignment SET result=? WHERE task=? AND slot=?',(_json(dict(claim=claim,claim_pin=claim_pin)),task,matches[0]['slot']))
        result_count=c.execute('SELECT COUNT(result) FROM compute_assignment WHERE task=?',(task,)).fetchone()[0]
        return dict(task=task,matching_claims=result_count,redundancy_complete=result_count==2,all_passed=all(r['status']=='passed' for r in actual),remote_work_proven=False,reward_authorized=False)


def compare_branches(path,publication,filename,proposals,regression,fix_cases,expected):
    """Identical fixtures; only improvements with all regression and fix tests pass.
    No automatic winner or release. Source and candidate hashes bind the report.
    """
    require(type(proposals) is dict and 1<=len(proposals)<=8 and all(_id(k) and type(v) is str for k,v in proposals.items()),'branch bounds')
    require(type(regression) is list and type(fix_cases) is list and 1<=len(regression)<=8 and 1<=len(fix_cases)<=8,'case bounds')
    with _connection(path) as c:source=_source(c,publication,filename)
    require(pin(expected) and digest([SCHEMA,'branches',publication,filename,digest(source),{k:digest(v) for k,v in proposals.items()},regression,fix_cases])==expected,'branch comparison pin')
    cases=regression+fix_cases;n=len(regression);baseline=run_restricted_cases(source,cases)
    require(all(r['status']=='passed' for r in baseline[:n]) and all(r['status'] in ('passed','failed') for r in baseline[n:]) and any(r['status']=='failed' for r in baseline[n:]),'baseline must demonstrate bug without failing regression')
    require(len({digest(v) for v in proposals.values()})==len(proposals),'duplicate branch source')
    results=[]
    for k,v in sorted(proposals.items()):
        outcome=run_restricted_cases(v,cases);results.append(dict(branch=k,source_pin=digest(v),results=outcome,eligible=v!=source and all(r['status']=='passed' for r in outcome)))
    with _connection(path) as c:_revision(c,publication,True)
    b=dict(publication=publication,filename=filename,comparison_pin=expected,baseline=baseline,branches=results,eligible=[r['branch'] for r in results if r['eligible']],winner=None,publication_authorized=False,training_authorized=False,reward_authorized=False)
    return dict(body=b,report_pin=digest(b))
