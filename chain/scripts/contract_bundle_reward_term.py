"""V24 synthetic reuse policy. Host must authenticate first publication,
current chain time, canonical product identity, integration and actors.
No on-chain proof, public private-data export, transfer or entitlement.
"""
import json
from datetime import datetime, timezone
from contract_community_intelligence import _dna, _revision
from contract_community_library import _int, _id, _connection
from contract_harmony import digest, pin, require

SCHEMA = 'inpinity.bundle-reward-term.study.v2'
REUSE = ('public-reuse', 'unique-reuse')
MAX_TIME = 253086767999


def anniversary(start, years):
    require(_int(start, 1) and start <= MAX_TIME and type(years) is int and 0 <= years <= 10, 'publication time or anniversary')
    try:
        t = datetime.fromtimestamp(start, timezone.utc)
        try:
            end = t.replace(year=t.year + years)
        except ValueError:
            end = t.replace(year=t.year + years, day=28)
        return int(end.timestamp())
    except (ValueError, OverflowError, OSError) as exc:
        raise ValueError('unsupported publication time') from exc


def expires_at(start):
    return anniversary(start, 10)


def reward_status(start, now):
    end = expires_at(start)
    require(_int(now, 1) and start <= now <= MAX_TIME, 'reward clock')
    age = sum(now >= anniversary(start, i) for i in range(1, 11))
    return dict(first_published=start, expires_at=end, completed_years=age,
                reward_bps=(10-age)*1000, status='LEGACY' if now>=end else 'REVIEW_ELIGIBLE',
                usage_expired=False, payment_authorized=False)


def public_legacy_status(path, attestation, expected):
    """Public-only status view; independently authenticated host time required.
    Does not grant access to inactive revisions or prove native inclusion.
    """
    require(type(attestation) is dict and set(attestation)=={'publication','root','first_published','as_of','root_evidence','time_evidence'} and all(pin(attestation[k]) for k in ('publication','root','root_evidence','time_evidence')) and pin(expected) and digest(attestation)==expected,'public status attestation')
    with _connection(path) as c:
        row,doc=_revision(c,attestation['publication']);lineage=_dna(c,row['pin'])
        require(doc['visibility']=='public' and lineage['root']==attestation['root'],'public family identity')
        return dict(reward_status(attestation['first_published'],attestation['as_of']),publication=row['pin'],root=lineage['root'],active=bool(row['current_active']),visibility='public',chain_anchor_verified=False)


def work_id(root, product):
    require(pin(root) and pin(product), 'reuse identity')
    return digest([SCHEMA, 'root-product', root, product])


def use_evidence(term, reviewer):
    return digest([SCHEMA, 'active-use', term['root'], term['publication'], term['used_at'], reviewer, term['active_use']])


def review_terms(c, prior, claims, attestation, expected, epoch):
    """Return normalized net claims; retain nominal amount and proof in term.
    No new reuse if pre-V24 reuse history lacks canonical product evidence.
    Caller must hold existing settlement writer lock. No monetary activation.
    """
    require(type(attestation) is dict and set(attestation)=={'schema','as_of','time_evidence','terms'} and attestation['schema']==SCHEMA and pin(expected) and digest(attestation)==expected and pin(attestation['time_evidence']), 'independent term attestation')
    now=attestation['as_of'];require(_int(now,1) and now<=MAX_TIME,'settlement time')
    terms=attestation['terms'];reuse={q['work']:q for q in claims if q['channel'] in REUSE}
    require(type(terms) is dict and set(terms)==set(reuse),'exact reuse term coverage')
    roots={};products=set();receipts=set()
    for entry in prior:
        require(entry['as_of']<=now,'settlement clock rollback')
        t=entry['term']
        if t is not None:
            identity=(t['first_published'],t['root_evidence'],entry['claim']['channel'])
            require(roots.setdefault(t['root'],identity)==identity,'historical root conflict')
            if reuse:
                require('active_use' in t,'legacy reuse requires separate reviewed migration')
                proof=t['active_use'];key=(t['root'],proof['product'])
                require(key not in products and proof['receipt'] not in receipts,'historical active-use replay')
                products.add(key);receipts.add(proof['receipt'])
    ep=c.execute('SELECT policy,policy_pin FROM epochs WHERE epoch=?',(epoch,)).fetchone()
    ip=c.execute('SELECT doc,policy_pin FROM intelligence_epochs WHERE epoch=?',(epoch,)).fetchone()
    require(ep is not None and ip is not None,'shared epoch required')
    p=json.loads(ep['policy']);ids_doc=json.loads(ip['doc'])
    require(digest(p)==ep['policy_pin'] and digest(ids_doc)==ip['policy_pin'],'epoch integrity')
    ids=ids_doc['identities'];normalized=[];audits={}
    for q in claims:
        if q['channel'] not in REUSE:
            normalized.append(q);continue
        t=terms[q['work']]
        require(type(t) is dict and set(t)=={'root','publication','first_published','used_at','root_evidence','reuse_evidence','active_use'} and all(pin(t[k]) for k in ('root','publication','root_evidence','reuse_evidence')) and t['reuse_evidence']==q['evidence'],'reuse term binding')
        start=t['first_published'];used=t['used_at'];end=expires_at(start)
        require(_int(used,1) and start<=used<=now<end,'reuse outside ten-year reward window')
        identity=(start,t['root_evidence'],q['channel'])
        require(roots.setdefault(t['root'],identity)==identity,'reward family clock cannot reset')
        proof=t['active_use']
        require(type(proof) is dict and set(proof)=={'product','consumer','controller','contributors','receipt','outcome'} and pin(proof['product']) and pin(proof['receipt']) and proof['outcome']=='verified-integration' and q['evidence']==use_evidence(t,q['reviewer']) and q['work']==work_id(t['root'],proof['product']),'active use evidence binding')
        authors=proof['contributors'];require(type(authors) is list and 0<len(authors)<=64 and all(_id(a) for a in authors) and authors==sorted(set(authors)) and q['beneficiary'] in authors,'contributor identity')
        actors=[*authors,proof['consumer'],proof['controller'],q['reviewer']]
        require(all(_id(a) and a in ids for a in actors),'known economic identities')
        ag={ids[a] for a in authors};cg=ids[proof['consumer']];rg=ids[q['reviewer']]
        require(cg==ids[proof['controller']] and cg not in ag and rg not in ag|{cg},'independent active use required')
        if q['channel']=='public-reuse':
            from contract_knowledge_legacy import copy_review
            require(copy_review(c,t['publication'])['reward_review_allowed'],'ambiguous copied source family')
            _revision(c,t['publication'],True);dna=_dna(c,t['publication'])
            require(dna['root']==t['root'] and authors==sorted({r['publisher'] for r in dna['chain']}),'public family or contributors mismatch')
        key=(t['root'],proof['product'])
        require(key not in products and proof['receipt'] not in receipts and c.execute('SELECT 1 FROM rewards WHERE root=? AND product=?',key).fetchone() is None,'duplicate family product or receipt')
        products.add(key);receipts.add(proof['receipt'])
        bps=reward_status(start,used)['reward_bps'];nominal=q['amount']
        require(_int(nominal,1) and nominal<=p['per_use'],'nominal per-use cap')
        paid=nominal*bps//10000;require(paid>0,'reward rounds to zero')
        normalized.append(dict(q,amount=paid));audits[q['work']]=dict(t,nominal_amount=nominal,decay_bps=bps)
    return now,audits,normalized
