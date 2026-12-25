"""Bounded public-only copy review and legacy presentation, no new ledger.
No code execution. A collision is ambiguity, not proof of plagiarism.
"""
import ast
from contract_community_intelligence import _revision, _dna
from contract_community_library import _connection
from contract_harmony import digest, pin, require

SCHEMA='inpinity.public-knowledge-legacy.study.v1'
MAX_ROWS=1024
MAX_BYTES=16*1024*1024


def genome(doc):
    parts=[]
    for name,source in doc['scripts'].items():
        ext=name.rsplit('.',1)[-1]
        if ext=='py':
            tree=ast.parse(source)
            for node in ast.walk(tree):
                body=getattr(node,'body',None)
                if isinstance(node,(ast.Module,ast.ClassDef,ast.FunctionDef,ast.AsyncFunctionDef)) and body and isinstance(body[0],ast.Expr) and isinstance(body[0].value,ast.Constant) and isinstance(body[0].value.value,str):
                    body.pop(0)
            value=ast.dump(tree,include_attributes=False)
        else:
            value=source
        parts.append([ext,value])
    return digest([SCHEMA,'source-genome',sorted(parts)])


def copy_review(c,publication):
    row,doc=_revision(c,publication,True);target=genome(doc)
    family=_dna(c,publication)['root'];matches=[];size=0
    rows=c.execute('SELECT pin,length(CAST(doc AS BLOB)) AS n FROM revisions ORDER BY pin LIMIT ?', (MAX_ROWS+1,)).fetchall()
    require(len(rows)<=MAX_ROWS,'copy review catalogue bound')
    for r in rows:
        size+=r['n'];require(size<=MAX_BYTES,'copy review byte bound')
        other,d=_revision(c,r['pin'])
        if genome(d)==target:
            root=_dna(c,other['pin'])['root']
            if root!=family:matches.append(dict(publication=other['pin'],root=root))
    return dict(schema=SCHEMA,publication=row['pin'],family=family,genome=target,conflicts=matches,scanned=len(rows),reward_review_allowed=not matches,semantic_equivalence_proven=False)


def review_public(path,publication):
    with _connection(path) as c:return copy_review(c,publication)


def legacy_hall(path,attestation,expected):
    """Explicit public selection, no ranking or claim of current chain state."""
    from contract_bundle_reward_term import reward_status
    require(type(attestation) is dict and set(attestation)=={'as_of','time_evidence','entries'} and pin(attestation['time_evidence']) and pin(expected) and digest(attestation)==expected,'legacy attestation')
    entries=attestation['entries'];require(type(entries) is list and 0<len(entries)<=64,'legacy selection bound')
    seen=set();items=[]
    with _connection(path) as c:
        for entry in entries:
            require(type(entry) is dict and set(entry)=={'publication','root','first_published','root_evidence'} and all(pin(entry[k]) for k in ('publication','root','root_evidence')),'legacy reference')
            row,doc=_revision(c,entry['publication'],True);dna=_dna(c,row['pin'])
            require(dna['root']==entry['root'] and dna['root'] not in seen,'legacy family identity')
            seen.add(dna['root']);status=reward_status(entry['first_published'],attestation['as_of'])
            require(status['status']=='LEGACY','not legacy')
            items.append(dict(publication=row['pin'],root=dna['root'],publisher=row['publisher'],title=doc['title'],first_published=status['first_published'],expires_at=status['expires_at'],reward_bps=0))
    body=dict(schema=SCHEMA,visibility='public',as_of=attestation['as_of'],items=items,chain_anchor_verified=False,payment_authorized=False)
    return dict(body=body,report_sha256=digest(body))
