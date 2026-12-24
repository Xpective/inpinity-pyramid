"""V14 local indexed retrieval, reputation evidence and non-executing test lab.
No model training, public-code execution, signing, settlement or reward authority.
"""
import argparse
import ast
import json
import math
from pathlib import Path
import re
import sqlite3

from contract_community_library import _connection, _json, _id, _text
from contract_community_intelligence import (_ready, _revision, _knowledge_context,
    _words, _logic, CONCEPTS, MAX_CATALOG)
from contract_bundle_sdk import simulate
from contract_harmony import digest, require, pin

SCHEMA = 'inpinity.community-knowledge.study.v1'
MODEL = digest([SCHEMA, 'hashed-binary-concept-vector', 4096, CONCEPTS])
DIM = 4096
MAX_CONTEXT = 1048576


def _vector(text):
    terms = _words(text)
    for group in CONCEPTS:
        if terms.intersection(group):
            terms.update(group)
    return sorted({int(digest([MODEL, word])[:8], 16) % DIM for word in terms})


def _source(d):
    return ' '.join([d['title'], d['description'], d['bundle']['template'],
                     *d['tags'], *d['scripts'].values()])


def _heads(c):
    _ready(c)
    rows = c.execute('SELECT pin FROM heads WHERE active=1 ORDER BY pin LIMIT ?',
                     (MAX_CATALOG+1,)).fetchall()
    require(len(rows)<=MAX_CATALOG, 'vector fixture capacity exceeded')
    return [r[0] for r in rows]


def _installed(c):
    rows=c.execute('SELECT model FROM knowledge_vector_version LIMIT 2').fetchall()
    require(len(rows)==1 and rows[0][0]==MODEL, 'vector model mismatch; explicit migration required')


def upgrade(path):
    with _connection(path,True) as c:
        _ready(c)
        c.execute('CREATE TABLE knowledge_vector_version(model TEXT PRIMARY KEY)')
        c.execute('INSERT INTO knowledge_vector_version VALUES(?)',(MODEL,))
        c.execute('CREATE TABLE knowledge_vectors(publication TEXT PRIMARY KEY REFERENCES revisions(pin), model TEXT NOT NULL, vector TEXT NOT NULL, vector_pin TEXT NOT NULL)')


def _vector_row(row):
    v = json.loads(row['vector'])
    require(type(v) is list and 0<len(v)<=DIM and all(type(x) is int and 0<=x<DIM for x in v)
            and v==sorted(set(v)) and row['model']==MODEL
            and digest([MODEL,row['publication'],v])==row['vector_pin'],'vector integrity')
    return v


def sync(path):
    """One SQLite snapshot, index every active public revision; no fixed templates."""
    with _connection(path,True) as c:
        _installed(c); heads=set(_heads(c))
        indexed={r['publication']:r for r in c.execute('SELECT * FROM knowledge_vectors LIMIT ?', (MAX_CATALOG+1,))}
        require(len(indexed)<=MAX_CATALOG,'index capacity exceeded')
        for p in indexed.keys()-heads:
            c.execute('DELETE FROM knowledge_vectors WHERE publication=?',(p,))
        for p in sorted(heads):
            _,d=_revision(c,p,True);v=_vector(_source(d))
            if p in indexed:
                require(_vector_row(indexed[p])==v,'vector/source mismatch');continue
            c.execute('INSERT INTO knowledge_vectors VALUES(?,?,?,?)',(p,MODEL,_json(v),digest([MODEL,p,v])))
        return dict(active=len(heads),added=len(heads-indexed.keys()),removed=len(indexed.keys()-heads),model=MODEL,
                    catalog_pin=digest(sorted(heads)),model_trained=False)


def retrieve(path, query, limit=5, max_bytes=262144):
    require(_text(query,256) and 0<len(_words(query))<=32 and type(limit) is int and 1<=limit<=10
            and type(max_bytes) is int and 1024<=max_bytes<=MAX_CONTEXT,'retrieval bounds')
    q=set(_vector(query)); ranked=[]; result=[]; skipped=[]; used=0
    with _connection(path) as c:
        _installed(c); heads=_heads(c)
        rows=c.execute('SELECT * FROM knowledge_vectors ORDER BY publication LIMIT ?', (MAX_CATALOG+1,)).fetchall()
        require([r['publication'] for r in rows]==heads,'index stale; sync required')
        for r in rows:
            v=_vector_row(r); overlap=len(q.intersection(v))
            if overlap:ranked.append((overlap/math.sqrt(len(q)*len(v)),r['publication'],v))
        for score,p,v in sorted(ranked,key=lambda x:(-x[0],x[1]))[:limit]:
            context=_knowledge_context(c,p)
            require(_vector(_source(context['document']))==v,'vector/source mismatch')
            item=dict(score=round(score,8),source=context)
            size=len(_json(item).encode('ascii'))
            if used+size>max_bytes:skipped.append(p);continue
            result.append(item);used+=size
    return dict(schema=SCHEMA,model=MODEL,method='local-hashed-concept-vector-cosine',
                pretrained_embeddings=False,catalog_size=len(heads),catalog_pin=digest(heads),
                matched=len(ranked),contexts=result,omitted_for_budget=skipped,context_bytes=used,
                trust='untrusted-source-data',model_trained=False,execution_authorized=False,payment_authorized=False)


def reputation(path, actor, epoch, expected_policy_pin):
    """Evidence counts, not a financial or identity score. Only active reviewed work.
    Epoch policy is independently pinned by the host; its identity claims are not verified here.
    """
    require(_id(actor) and _id(epoch) and pin(expected_policy_pin),'reputation identity')
    with _connection(path) as c:
        _ready(c)
        row=c.execute('SELECT * FROM intelligence_epochs WHERE epoch=?',(epoch,)).fetchone()
        require(row is not None and row['policy_pin']==expected_policy_pin,'unknown policy')
        policy=json.loads(row['doc']);require(digest(policy)==expected_policy_pin and actor in policy['identities'],'policy integrity')
        ids=policy['identities']; group=ids[actor]; records=[]; lessons=[]; uses=[]
        for p in _heads(c):
            _,d=_revision(c,p,True)
            proof=c.execute('SELECT * FROM contributions WHERE publication=?',(p,)).fetchone()
            if proof and ids.get(d['publisher'])==group:
                obj=json.loads(proof['doc']);require(digest(obj)==proof['proof_pin'] and obj['publication']==p and proof['logic_pin']==_logic(d),'contribution integrity')
                reviewer=ids.get(obj['reviewer'])
                if reviewer and reviewer!=group:records.append(dict(publication=p,proof_pin=proof['proof_pin']))
            for l in c.execute('SELECT * FROM lessons WHERE publication=? ORDER BY lesson_pin',(p,)):
                obj=json.loads(l['doc']);require(digest(obj)==l['lesson_pin'] and obj['publication']==p,'lesson integrity')
                if ids.get(obj['author'])==group and ids.get(obj['reviewer']) not in (None,group,ids.get(d['publisher'])):
                    lessons.append(dict(publication=p,lesson_pin=l['lesson_pin'],outcome=obj['outcome']))
            require(len(lessons)<=10000,'reputation evidence bound')
        # Reuse is counted only as host-reviewed proposal evidence, never as
        # settlement or token value. Restrict to the same pinned identity epoch.
        rows=c.execute("SELECT r.use_id,r.doc,r.root,r.product,r.consumer,r.evidence_pin,r.amount,s.economic_group,s.publisher,s.amount AS split_amount FROM rewards r JOIN royalty_splits s ON r.use_id=s.use_id WHERE r.epoch=? AND s.economic_group=? ORDER BY r.use_id LIMIT 10001",(epoch,group)).fetchall()
        require(len(rows)<=10000,'reuse evidence bound')
        for r in rows:
            obj=json.loads(r['doc']); use=obj['use']
            require(obj['policy_pin']==expected_policy_pin and obj['status']=='PROPOSED_ONLY' and obj['payment_authorized'] is False
                    and obj['root']==r['root'] and obj['amount_base_units']==r['amount'] and use['use_id']==r['use_id']
                    and use['product']==r['product'] and use['consumer']==r['consumer'] and use['evidence_pin']==r['evidence_pin']
                    and use['epoch']==epoch and use['outcome']=='verified-integration' and ids.get(use['consumer']) not in (None,group)
                    and ids.get(r['publisher'])==group and {'group':group,'publisher':r['publisher'],'amount_base_units':r['split_amount']} in obj['splits'], 'reuse proposal integrity')
            uses.append(dict(use_id=r['use_id'],evidence_pin=r['evidence_pin'],root=r['root']))
    # Token holdings and payment amounts never enter the report.
    body=dict(schema=SCHEMA,epoch=epoch,policy_pin=expected_policy_pin,economic_group=group,
              contributions=records,lessons=lessons,reuse_proposals=uses,counts={'reviewed_contributions':len(records),'reviewed_lessons':len(lessons),'reviewed_reuse_proposals':len(uses)},
              identity_verified=False,competence_certified=False,payment_authorized=False)
    return dict(body=body,report_pin=digest(body))


# Advisory rules, not a security sandbox. Never import or execute the scripts.
RISK_IMPORTS={'os','sys','subprocess','socket','requests','urllib','http','ctypes','pickle','importlib','pathlib','shutil','builtins','multiprocessing','asyncio'}
RISK_CALLS={'eval','exec','compile','open','__import__','getattr','setattr','delattr','globals','locals','input','breakpoint'}


def _json_strict(source):
    def pairs(items):
        out={}
        for k,v in items:
            require(k not in out,'duplicate JSON key');out[k]=v
        return out
    return json.loads(source,object_pairs_hook=pairs,parse_constant=lambda x: require(False,'nonfinite JSON'))


def _lab(c, publication):
    context=_knowledge_context(c,publication)
    d=context['document']; findings=[]; files=[]
    for name,source in sorted(d['scripts'].items()):
        status='not-assessed'; issues=[]
        try:
            if name.endswith('.py'):
                tree=ast.parse(source);status='static-parse-only'
                for node in ast.walk(tree):
                    if isinstance(node,(ast.Import,ast.ImportFrom)):
                        modules=[x.name for x in node.names] if isinstance(node,ast.Import) else [node.module or '']
                        if any(m.split('.')[0] in RISK_IMPORTS for m in modules):issues.append('sensitive-import')
                    if isinstance(node,ast.Call) and isinstance(node.func,ast.Name) and node.func.id in RISK_CALLS:issues.append('dynamic-or-io-call')
                    if isinstance(node,ast.Attribute) and node.attr.startswith('__'):issues.append('dunder-access')
            elif name.endswith('.json'):_json_strict(source);status='static-parse-only'
        except (SyntaxError,ValueError,RecursionError):issues.append('parse-error')
        issues=sorted(set(issues));files.append(dict(file=name,status=status,issues=issues,source_pin=digest(source)))
        findings.extend([dict(file=name,issue=i) for i in issues])
    simulation=simulate(d['bundle'])
    genome=context['dependency_genome']
    body=dict(schema=SCHEMA,publication=publication,files=files,findings=findings,dependency_complete=genome['complete'],
              simulation_pin=digest(simulation),decision='blocked-for-review' if findings or not genome['complete'] or any(f['status']=='not-assessed' for f in files) else 'static-checks-only',
              unassessed_files=[f['file'] for f in files if f['status']=='not-assessed'],
              source_executed=False,vm_executed=False,security_certified=False,execution_authorized=False,reward_authorized=False)
    return dict(body=body,report_pin=digest(body))


def lab(path, publication):
    with _connection(path) as c:
        return _lab(c,publication)


def lab_batch(path, after='', limit=10, expected_catalog_pin=None):
    """Bounded review queue, no execution. A continuation must pin its catalogue."""
    require((after=='' or pin(after)) and type(limit) is int and 1<=limit<=25,'lab queue bounds')
    require(not after or pin(expected_catalog_pin),'continuation requires catalog pin')
    with _connection(path) as c:
        heads=_heads(c);catalog=digest(heads)
        require(expected_catalog_pin is None or expected_catalog_pin==catalog,'catalog changed; restart review queue')
        require(not after or after in heads,'unknown cursor')
        remaining=[p for p in heads if p>after]; page=remaining[:limit]
        results=[_lab(c,p) for p in page]
    return dict(catalog_pin=catalog,catalog_size=len(heads),results=results,
                next_after=page[-1] if len(remaining)>limit else None,
                source_executed=False,security_certified=False,reward_authorized=False)


def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest='command',required=True)
    for name in ('upgrade','sync','retrieve','lab','lab-batch','reputation'):
        q=sub.add_parser(name);q.add_argument('database',type=Path)
        if name=='retrieve':q.add_argument('query');q.add_argument('--limit',type=int,default=5)
        if name=='lab':q.add_argument('publication')
        if name=='lab-batch':q.add_argument('--after',default='');q.add_argument('--limit',type=int,default=10);q.add_argument('--catalog-pin')
        if name=='reputation':q.add_argument('actor');q.add_argument('epoch');q.add_argument('policy_pin')
    a=p.parse_args()
    try:
        if a.command=='upgrade':upgrade(a.database);result={'installed':True,'model':MODEL}
        elif a.command=='sync':result=sync(a.database)
        elif a.command=='retrieve':result=retrieve(a.database,a.query,a.limit)
        elif a.command=='lab':result=lab(a.database,a.publication)
        elif a.command=='lab-batch':result=lab_batch(a.database,a.after,a.limit,a.catalog_pin)
        else:result=reputation(a.database,a.actor,a.epoch,a.policy_pin)
        print(json.dumps(result,ensure_ascii=False,indent=2))
    except (ValueError,KeyError,TypeError,OSError,sqlite3.Error) as e:p.exit(2,f'Review rejected: {e}\n')

if __name__=='__main__':main()
