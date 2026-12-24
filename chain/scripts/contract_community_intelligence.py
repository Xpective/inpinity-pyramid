"""V13 community library extension: retrieval, provenance and reward proposals only.
Host pins are trust inputs, not identity, quality, execution or payment proofs.
Never execute retrieved source. No network, signer, mint or custody access.
"""
import argparse
import ast
from collections import Counter
import json
import re
from pathlib import Path

from contract_community_library import (_connection, _validate, _id, _int, _text,
                                        _json, MAX_INT)
from contract_harmony import digest, pin, require

SCHEMA='inpinity.community-intelligence.study.v1'
MAX_CATALOG=10000
MAX_DEPTH=64
MAX_GRAPH=1024
# Transparent concept expansion, not a trained embedding model.
CONCEPTS=(('crafting','forge','schmiede','herstellung','craft'),
          ('marketplace','market','handel','marktplatz','shop'),
          ('staking','vault','tresor','escrow','deposit'),
          ('inventory','resources','ressourcen','inventar','resource'),
          ('governance','dao','abstimmung','voting','vote'),
          ('nft','collectible','sammlerstueck','sammlerstück'),
          ('liquidity','liquidität','dex','swap','exchange'))


def upgrade(path):
    """Explicit local fixture schema extension; preserve all V12 rows."""
    with _connection(path,True) as c:
        require(c.execute("SELECT 1 FROM sqlite_master WHERE name='intelligence_version'").fetchone() is None,'extension already installed')
        for sql in (
            'CREATE TABLE intelligence_version(version INTEGER PRIMARY KEY CHECK(version=1))',
            'CREATE TABLE dependency_genome(publication TEXT PRIMARY KEY REFERENCES revisions(pin),doc TEXT NOT NULL,doc_pin TEXT NOT NULL)',
            'CREATE TABLE lessons(lesson_pin TEXT PRIMARY KEY,publication TEXT NOT NULL REFERENCES revisions(pin),doc TEXT NOT NULL)',
            'CREATE INDEX lessons_publication ON lessons(publication)',
            'CREATE TABLE contributions(publication TEXT PRIMARY KEY REFERENCES revisions(pin),proof_pin TEXT NOT NULL UNIQUE,logic_pin TEXT NOT NULL UNIQUE,doc TEXT NOT NULL)',
            'CREATE TABLE intelligence_epochs(epoch TEXT PRIMARY KEY REFERENCES epochs(epoch),policy_pin TEXT NOT NULL,doc TEXT NOT NULL)',
            'CREATE TABLE royalty_splits(use_id TEXT NOT NULL REFERENCES rewards(use_id),economic_group TEXT NOT NULL,publisher TEXT NOT NULL,amount INTEGER NOT NULL CHECK(amount>0),PRIMARY KEY(use_id,economic_group))',
            'CREATE TABLE reuse_groups(use_id TEXT PRIMARY KEY REFERENCES rewards(use_id),epoch TEXT NOT NULL,consumer_group TEXT NOT NULL,product TEXT NOT NULL)',
            'CREATE INDEX reuse_groups_epoch ON reuse_groups(epoch,consumer_group)',
            'CREATE INDEX royalties_group ON royalty_splits(economic_group)',
            "CREATE TRIGGER v13_reward_guard BEFORE INSERT ON rewards WHEN NOT EXISTS (SELECT 1 FROM intelligence_epochs WHERE epoch=NEW.epoch) OR COALESCE(json_array_length(NEW.doc,'$.splits'),0)=0 BEGIN SELECT RAISE(ABORT,'V13 reviewed royalty proposal required'); END"):
            c.execute(sql)
        c.execute('INSERT INTO intelligence_version VALUES(1)')


def _ready(c):
    row=c.execute('SELECT version FROM intelligence_version').fetchone()
    require(row is not None and row[0]==1,'extension version')


def _revision(c,p,active=False):
    require(pin(p),'publication identity')
    row=c.execute('SELECT r.*,COALESCE(h.active,0) AS current_active FROM revisions r LEFT JOIN heads h ON h.pin=r.pin WHERE r.pin=?',(p,)).fetchone()
    require(row is not None and (not active or row['current_active']==1),'unknown or inactive revision')
    stored=json.loads(row['doc']); d=stored['document']; actual,review_pin,content=_validate(d)
    require(actual==p and review_pin==stored['review_pin'] and content==row['content_pin'] and all(row[k]==d[k] for k in ('listing','revision','publisher','previous','fork')),'revision integrity')
    return row,d


def _dna(c,p):
    # Walk revision/fork predecessors, preserving both links in each record.
    chain=[]; seen=set(); root=None
    while p:
        require(p not in seen and len(chain)<MAX_DEPTH,'lineage cycle or bound');seen.add(p)
        row,d=_revision(c,p)
        require(root is None or row['root']==root,'lineage root mismatch');root=row['root']
        chain.append(dict(publication_pin=p,listing=d['listing'],revision=d['revision'],publisher=d['publisher'],previous=d['previous'],fork=d['fork'],content_pin=row['content_pin']))
        if d['previous']:
            prior,_=_revision(c,d['previous']);require(prior['listing']==row['listing'] and prior['publisher']==row['publisher'] and prior['revision']+1==row['revision'] and prior['fork']==row['fork'],'revision lineage')
        else: require(d['revision']==1,'initial lineage')
        p=d['previous'] or d['fork']
    require(chain and chain[-1]['publication_pin']==root,'missing lineage root')
    return dict(root=root,chain=chain,dna_pin=digest([SCHEMA,'dna',chain]))


def dna(path,p):
    with _connection(path) as c: _ready(c);return _dna(c,p)


def _words(s):
    return set(re.findall(r'[^\W_]+',s.casefold(),flags=re.UNICODE))


def semantic_search(path,query,limit=20):
    require(_text(query,256) and _int(limit,1) and limit<=100,'query bounds')
    direct=_words(query);require(0<len(direct)<=32,'query terms')
    expanded=set(direct)
    for group in CONCEPTS:
        if direct.intersection(group): expanded.update(group)
    with _connection(path) as c:
        _ready(c)
        count=c.execute('SELECT COUNT(*) FROM heads WHERE active=1').fetchone()[0]
        require(count<=MAX_CATALOG,'semantic fixture capacity; use paginated discovery')
        candidates=[]
        for row in c.execute('SELECT r.pin,r.doc FROM heads h JOIN revisions r ON r.pin=h.pin WHERE h.active=1'):
            d=json.loads(row['doc'])['document']; terms=_words(' '.join([d['title'],d['description'],d['bundle']['template'],*d['tags'],*d['scripts'].values()]))
            exact=sorted(direct&terms);related=sorted((expanded-direct)&terms)
            if exact or related: candidates.append((3*len(exact)+len(related),row['pin'],exact,related))
        items=[]
        for score,p,exact,related in sorted(candidates,key=lambda x:(-x[0],x[1]))[:limit]:
            _,d=_revision(c,p,True)
            items.append(dict(publication_pin=p,title=d['title'],score=score,exact=exact,related=related))
    return dict(items=items,scanned=count,matched=len(candidates),method='deterministic-concept-expansion',embedding_model=False,execution_authorized=False)


def set_dependencies(path,document,expected_pin):
    require(type(document) is dict and set(document)=={'publication','dependencies','review_evidence'} and pin(document['publication']) and pin(document['review_evidence']) and digest(document)==expected_pin,'dependency declaration pin')
    deps=document['dependencies'];require(type(deps) is list and len(deps)<=32 and all(pin(x) for x in deps) and len(set(deps))==len(deps),'dependency bounds')
    with _connection(path,True) as c:
        _ready(c);row,_=_revision(c,document['publication'],True)
        # Only previously reviewed dependency declarations; no unresolved cycles.
        todo=list(deps);seen=set()
        while todo:
            p=todo.pop()
            if p in seen:continue
            require(len(seen)<MAX_GRAPH,'dependency graph bound');seen.add(p)
            target,_=_revision(c,p,True);require(target['listing']!=row['listing'],'dependency cycle across revisions')
            stored=c.execute('SELECT * FROM dependency_genome WHERE publication=?',(p,)).fetchone();require(stored is not None,'dependency has no reviewed declaration')
            d=json.loads(stored['doc']);require(digest(d)==stored['doc_pin'] and d['publication']==p,'dependency integrity');todo.extend(d['dependencies'])
        require(c.execute('SELECT 1 FROM dependency_genome WHERE publication=?',(row['pin'],)).fetchone() is None,'dependency declaration immutable')
        c.execute('INSERT INTO dependency_genome VALUES(?,?,?)',(row['pin'],_json(document),expected_pin))


def _genome(c,p):
    todo=[p];seen=set();nodes=[];stale=[];missing=[]
    while todo:
        key=todo.pop()
        if key in seen:continue
        require(len(seen)<MAX_GRAPH,'dependency graph bound');seen.add(key)
        row,_=_revision(c,key)
        if not row['current_active']:stale.append(key)
        stored=c.execute('SELECT * FROM dependency_genome WHERE publication=?',(key,)).fetchone()
        if stored is None: missing.append(key);continue
        d=json.loads(stored['doc']);require(digest(d)==stored['doc_pin'] and d['publication']==key,'dependency integrity')
        nodes.append(d);todo.extend(d['dependencies'])
    return dict(nodes=sorted(nodes,key=lambda x:x['publication']),stale=sorted(stale),missing=sorted(missing),complete=not(stale or missing),execution_authorized=False)


def record_lesson(path,lesson,expected_pin):
    require(type(lesson) is dict and set(lesson)=={'publication','author','reviewer','finding','test_evidence','outcome'} and pin(lesson['publication']) and pin(lesson['test_evidence']) and _id(lesson['author']) and _id(lesson['reviewer']) and lesson['author']!=lesson['reviewer'] and _text(lesson['finding'],4096) and lesson['outcome'] in ('verified-fix','verified-limitation','verified-pattern') and digest(lesson)==expected_pin,'reviewed lesson')
    with _connection(path,True) as c:
        _ready(c);row,_=_revision(c,lesson['publication'],True);require(lesson['reviewer']!=row['publisher'],'publisher cannot review own lesson')
        require(c.execute('SELECT COUNT(*) FROM lessons WHERE publication=?',(row['pin'],)).fetchone()[0]<256,'lesson bound')
        require(c.execute('SELECT 1 FROM lessons WHERE lesson_pin=?',(expected_pin,)).fetchone() is None,'lesson already recorded')
        c.execute('INSERT INTO lessons VALUES(?,?,?)',(expected_pin,row['pin'],_json(lesson)))


def _knowledge_context(c,p):
    _ready(c);_,d=_revision(c,p,True);lessons=[]
    for row in c.execute('SELECT * FROM lessons WHERE publication=? ORDER BY lesson_pin',(p,)):
        item=json.loads(row['doc']);require(digest(item)==row['lesson_pin'] and item['publication']==p,'lesson integrity');lessons.append(dict(lesson_pin=row['lesson_pin'],lesson=item))
    return dict(publication_pin=p,document=d,dna=_dna(c,p),dependency_genome=_genome(c,p),lessons=lessons,trust='untrusted-source-data',model_trained=False,execution_authorized=False,payment_authorized=False)


def knowledge_context(path,p):
    with _connection(path) as c:
        return _knowledge_context(c,p)

def retrieve(path,query,limit=5,max_bytes=262144):
    """Bounded AI tool response; retrieve exact source refs on demand, never execute.

    Search and context reads use separate snapshots. If a revision is withdrawn
    between them, fail closed and let the caller retry the query.
    """
    require(type(limit) is int and 1<=limit<=10 and type(max_bytes) is int and 1024<=max_bytes<=1048576,'context bounds')
    matches=semantic_search(path,query,limit);contexts=[];omitted=[];size=0
    for item in matches['items']:
        context=knowledge_context(path,item['publication_pin']);n=len(_json(context).encode('ascii'))
        if size+n>max_bytes:omitted.append(item['publication_pin']);continue
        contexts.append(context);size+=n
    return dict(search=matches,contexts=contexts,omitted_for_budget=omitted,context_bytes=size,trust='untrusted-source-data',model_trained=False,execution_authorized=False)


def _logic(d):
    # Python AST strips comments, formatting and docstrings. Other formats are
    # not assessed for substantive change by this fixture; human review required.
    result=[]
    for name,source in d['scripts'].items():
        if name.endswith('.py'):
            tree=ast.parse(source)
            for node in ast.walk(tree):
                body=getattr(node,'body',None)
                if isinstance(body,list) and body and isinstance(body[0],ast.Expr) and isinstance(body[0].value,ast.Constant) and isinstance(body[0].value.value,str):body.pop(0)
            result.append(ast.dump(tree,include_attributes=False))
    return digest(sorted(result)) if result else None


def prove_contribution(path,proof,expected_pin):
    require(type(proof) is dict and set(proof)=={'publication','reviewer','test_evidence','quality_evidence','outcome'} and all(pin(proof[k]) for k in ('publication','test_evidence','quality_evidence')) and _id(proof['reviewer']) and proof['outcome']=='substantive-reviewed' and digest(proof)==expected_pin,'contribution review pin')
    with _connection(path,True) as c:
        _ready(c);row,d=_revision(c,proof['publication'],True);require(proof['reviewer']!=row['publisher'],'self contribution review')
        value=_logic(d);require(value is not None,'non-Python substantive review not supported in fixture')
        parent=d['previous'] or d['fork']
        if parent:
            _,old=_revision(c,parent);require(value!=_logic(old),'cosmetic or unchanged Python logic')
        require(c.execute('SELECT 1 FROM contributions WHERE publication=? OR proof_pin=?',(row['pin'],expected_pin)).fetchone() is None,'contribution already recorded')
        require(c.execute('SELECT 1 FROM contributions WHERE logic_pin=?',(value,)).fetchone() is None,'identical Python logic already reviewed')
        c.execute('INSERT INTO contributions VALUES(?,?,?,?)',(row['pin'],expected_pin,value,_json(proof)))


def configure_epoch(path,policy,expected_pin):
    require(type(policy) is dict and set(policy)=={'epoch','identities','max_consumer_uses','root_bps','identity_evidence'} and _id(policy['epoch']) and pin(policy['identity_evidence']) and digest(policy)==expected_pin and _int(policy['max_consumer_uses'],1) and _int(policy['root_bps'],1) and policy['root_bps']<10000,'intelligence policy')
    ids=policy['identities'];require(type(ids) is dict and 0<len(ids)<=MAX_CATALOG and all(_id(a) and _id(g) for a,g in ids.items()),'host economic identities')
    with _connection(path,True) as c:
        _ready(c);require(c.execute('SELECT 1 FROM epochs WHERE epoch=?',(policy['epoch'],)).fetchone() is not None,'unknown base epoch')
        require(c.execute('SELECT 1 FROM rewards WHERE epoch=?',(policy['epoch'],)).fetchone() is None,'legacy epoch already used')
        require(c.execute('SELECT 1 FROM intelligence_epochs WHERE epoch=?',(policy['epoch'],)).fetchone() is None,'identity policy immutable')
        c.execute('INSERT INTO intelligence_epochs VALUES(?,?,?)',(policy['epoch'],expected_pin,_json(policy)))


def propose_royalty(path,use,expected_pin):
    """One shared reward ledger, split proposals only. Host authenticates all inputs."""
    fields={'use_id','publication_pin','consumer','product','product_controller','epoch','outcome','evidence_pin'}
    require(type(use) is dict and set(use)==fields and all(pin(use[k]) for k in ('use_id','publication_pin','product','evidence_pin')) and all(_id(use[k]) for k in ('consumer','product_controller','epoch')) and use['outcome']=='verified-integration' and digest(use)==expected_pin,'reuse evidence')
    with _connection(path,True) as c:
        _ready(c);row,_=_revision(c,use['publication_pin'],True);lineage=_dna(c,row['pin']);genome=_genome(c,row['pin']);require(genome['complete'],'dependency review stale or incomplete')
        ep=c.execute('SELECT * FROM epochs WHERE epoch=?',(use['epoch'],)).fetchone();policy=c.execute('SELECT * FROM intelligence_epochs WHERE epoch=?',(use['epoch'],)).fetchone();require(ep is not None and policy is not None,'unconfigured reward epoch')
        p=json.loads(ep['policy']);q=json.loads(policy['doc']);require(digest(p)==ep['policy_pin'] and digest(q)==policy['policy_pin'],'policy integrity');ids=q['identities']
        def group(actor):
            require(actor in ids,'unknown economic identity');return ids[actor]
        consumer=group(use['consumer']);require(consumer==group(use['product_controller']),'controller mismatch')
        # Current revision and each distinct ancestor publisher need approved contributions.
        authors={};all_groups={group(item['publisher']) for item in lineage['chain']};root_author=lineage['chain'][-1]['publisher'];root_group=group(root_author)
        for item in lineage['chain']:
            author=item['publisher'];g=group(author)
            if g in authors and item['publication_pin']!=lineage['root']:continue
            proof=c.execute('SELECT * FROM contributions WHERE publication=?',(item['publication_pin'],)).fetchone();require(proof is not None,'missing substantive contribution')
            d=json.loads(proof['doc']);_,revision=_revision(c,item['publication_pin']);require(digest(d)==proof['proof_pin'] and d['publication']==item['publication_pin'] and proof['logic_pin']==_logic(revision) and group(d['reviewer']) not in all_groups|{consumer},'related reviewer or contribution integrity')
            authors.setdefault(g,author)
        require(consumer not in all_groups,'related-party reuse')
        require(c.execute('SELECT 1 FROM rewards WHERE use_id=? OR evidence_pin=? OR (root=? AND product=?)',(use['use_id'],use['evidence_pin'],row['root'],use['product'])).fetchone() is None,'duplicate reuse')
        require(c.execute('SELECT COUNT(*) FROM reuse_groups WHERE epoch=? AND consumer_group=?',(use['epoch'],consumer)).fetchone()[0]<q['max_consumer_uses'],'consumer group cap')
        amount=p['per_use'];total=c.execute('SELECT COALESCE(SUM(amount),0) FROM rewards WHERE epoch=?',(use['epoch'],)).fetchone()[0];require(total+amount<=p['budget'],'epoch budget exhausted')
        other=sorted(set(authors)-{root_group});root_share=amount*q['root_bps']//10000 if other else amount
        allocations={root_group:root_share};remainder=amount-root_share
        require(root_share>0 and remainder>=len(other),'reward too small for all contributing groups')
        for i,g in enumerate(other): allocations[g]=remainder//len(other)+(i<remainder%len(other))
        require(sum(allocations.values())==amount,'royalty conservation')
        splits=[]
        for g,n in sorted(allocations.items()):
            if not n:continue
            spent=c.execute('SELECT COALESCE(SUM(s.amount),0) FROM royalty_splits s JOIN rewards r ON r.use_id=s.use_id WHERE r.epoch=? AND s.economic_group=?',(use['epoch'],g)).fetchone()[0]
            require(spent+n<=p['per_author'],'economic group reward cap');splits.append(dict(group=g,publisher=root_author if g==root_group else authors[g],amount_base_units=n))
        result=dict(use=use,root=row['root'],publisher=row['publisher'],amount_base_units=amount,denom=p['denom'],splits=splits,policy_pin=policy['policy_pin'],status='PROPOSED_ONLY',payment_authorized=False,mint_authorized=False,identity_verified=False)
        c.execute('INSERT INTO rewards VALUES(?,?,?,?,?,?,?,?,?)',(use['use_id'],row['root'],use['product'],use['consumer'],row['publisher'],use['evidence_pin'],use['epoch'],amount,_json(result)))
        c.execute('INSERT INTO reuse_groups VALUES(?,?,?,?)',(use['use_id'],use['epoch'],consumer,use['product']))
        c.executemany('INSERT INTO royalty_splits VALUES(?,?,?,?)',[(use['use_id'],s['group'],s['publisher'],s['amount_base_units']) for s in splits])
    return result


def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest='command',required=True)
    for command in ('upgrade','search','context','dna','retrieve'):
        s=sub.add_parser(command);s.add_argument('database',type=Path)
        if command!='upgrade':s.add_argument('value')
    args=p.parse_args()
    if args.command=='upgrade':upgrade(args.database);out={'schema_version':1,'payment_authorized':False}
    else:out={'search':semantic_search,'context':knowledge_context,'dna':dna,'retrieve':retrieve}[args.command](args.database,args.value)
    print(json.dumps(out,ensure_ascii=False,indent=2))

if __name__=='__main__':main()
