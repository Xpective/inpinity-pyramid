"""One read-only Community Pool reconciliation across contribution channels.
No writes or new ledger. Host must authenticate evidence, canonical action IDs,
current budget and economic identity policy. Outputs are NOT reservations.
"""
import json
from collections import Counter
from contract_community_library import _connection, _id, _int
from contract_community_intelligence import _ready
from contract_harmony import digest, pin, require

SCHEMA = 'inpinity.community-reward-router.study.v1'
CHANNELS = ('public-reuse','unique-reuse','learning','compute','storage','security')
LIMIT = 10000


def _rows(c):
    rows = c.execute('SELECT * FROM rewards ORDER BY use_id LIMIT ?', (LIMIT+1,)).fetchall()
    require(len(rows)<=LIMIT, 'existing ledger bound')
    result=[]
    for r in rows:
        d=json.loads(r['doc']);s=c.execute('SELECT economic_group,publisher,amount FROM royalty_splits WHERE use_id=? ORDER BY economic_group',(r['use_id'],)).fetchall()
        require(pin(r['use_id']) and pin(r['evidence_pin']) and _int(r['amount'],1), 'existing proposal identity')
        splits=[dict(group=x['economic_group'],publisher=x['publisher'],amount_base_units=x['amount']) for x in s]
        require(d.get('status')=='PROPOSED_ONLY' and d.get('payment_authorized') is False and d.get('mint_authorized') is False and d.get('amount_base_units')==r['amount'] and d.get('splits')==splits and splits and sum(x['amount_base_units'] for x in splits)==r['amount'] and all(_int(x['amount_base_units'],1) for x in splits), 'existing royalty reconciliation')
        result.append(dict(use_id=r['use_id'],evidence=r['evidence_pin'],epoch=r['epoch'],amount=r['amount'],splits=splits))
    return result


def existing_snapshot(path):
    with _connection(path) as c:
        _ready(c);rows=_rows(c)
    return dict(rows=rows,head=digest([SCHEMA,'existing',rows]))


def review(path, epoch, expected_head, policy, policy_pin, claims, claims_pin):
    """Reconcile a pinned existing public ledger plus host-attested candidates.
    Host normalizes the SAME action across all channels into one opaque work ID.
    It must retain the legacy mapping across epochs and authenticate completeness.
    Unique plaintext, lineage, prompt titles and source never enter this router.
    """
    require(_id(epoch) and pin(expected_head) and pin(policy_pin) and digest(policy)==policy_pin and pin(claims_pin) and digest(claims)==claims_pin,'independent review pins')
    require(type(policy) is dict and set(policy)=={'epoch','existing_head','legacy_actions','channel_caps','budget_evidence'} and policy['epoch']==epoch and policy['existing_head']==expected_head and pin(policy['budget_evidence']),'policy fields')
    caps=policy['channel_caps'];require(type(caps) is dict and set(caps)==set(CHANNELS) and all(_int(n) for n in caps.values()),'channel caps')
    require(type(claims) is list and len(claims)<=1024,'claim bounds')
    with _connection(path) as c:
        _ready(c);rows=_rows(c);require(digest([SCHEMA,'existing',rows])==expected_head,'stale ledger snapshot')
        ep=c.execute('SELECT * FROM epochs WHERE epoch=?',(epoch,)).fetchone(); q=c.execute('SELECT * FROM intelligence_epochs WHERE epoch=?',(epoch,)).fetchone()
        require(ep is not None and q is not None,'existing shared epoch required')
        p=json.loads(ep['policy']); identities=json.loads(q['doc']);require(digest(p)==ep['policy_pin'] and digest(identities)==q['policy_pin'] and p['denom']=='uinpi','epoch integrity')
        require(sum(caps.values())<=p['budget'],'overcommitted channel caps')
        legacy=policy['legacy_actions'];require(type(legacy) is dict and set(legacy)=={r['use_id'] for r in rows} and all(pin(v) for v in legacy.values()) and len(set(legacy.values()))==len(legacy),'complete unique legacy mapping')
        used=set(legacy.values());evidence={r['evidence'] for r in rows};require(len(evidence)==len(rows),'legacy duplicate evidence')
        groups=Counter();channels=Counter();total=0
        for r in rows:
            if r['epoch']!=epoch:continue
            total+=r['amount'];channels['public-reuse']+=r['amount']
            for s in r['splits']:
                require(identities['identities'].get(s['publisher'])==s['group'],'legacy group drift')
                groups[s['group']]+=s['amount_base_units']
        require(total<=p['budget'] and channels['public-reuse']<=caps['public-reuse'] and all(v<=p['per_author'] for v in groups.values()),'existing budget exceeded')
        planned=[]
        for claim in claims:
            require(type(claim) is dict and set(claim)=={'work','evidence','channel','beneficiary','reviewer','amount'},'claim fields')
            w,e,ch,a,r,n=(claim[k] for k in ('work','evidence','channel','beneficiary','reviewer','amount'))
            require(pin(w) and pin(e) and w not in used and e not in evidence,'cross-channel replay')
            ids=identities['identities'];require(ch in CHANNELS and _id(a) and _id(r) and a in ids and r in ids and ids[a]!=ids[r] and _int(n,1) and n<=p['per_use'],'independent claim and amount required')
            require(total+n<=p['budget'] and channels[ch]+n<=caps[ch] and groups[ids[a]]+n<=p['per_author'],'shared budget or group cap')
            total+=n;channels[ch]+=n;groups[ids[a]]+=n;used.add(w);evidence.add(e);planned.append(dict(claim))
    body=dict(schema=SCHEMA,epoch=epoch,existing_head=expected_head,policy_pin=policy_pin,claims_pin=claims_pin,proposals=planned,total_proposed=total,remaining=p['budget']-total,channel_totals=dict(channels),status='PRIVATE_REVIEW_ONLY',reservation_authorized=False,payment_authorized=False,mint_authorized=False,public_export_authorized=False)
    return dict(body=body,report_sha256=digest(body))
