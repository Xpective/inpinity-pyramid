"""Offline product continuity and event intent planning. No VM, signer or writes.
Host must authenticate origin, manifests, checkpoint evidence, policy and ledger.
A matching hash is not proof; outputs never authorize execution or settlement.
"""
import re
from contract_harmony import digest, require, pin, name
from event_finality_gateway import classify

SCHEMA = 'inpinity.product-guardian.study.v1'
LIMIT = 1024


def _pinned(doc, expected):
    require(pin(expected) and digest(doc) == expected, 'declaration pin mismatch')


def product_history(origin_network, origin_pin, rows, history_pin):
    """Derive identity from existing project origin; no separate registry."""
    require(pin(origin_network) and pin(origin_pin), 'origin identity')
    require(type(rows) is list and 0 < len(rows) <= LIMIT, 'history bound')
    _pinned(rows, history_pin)
    product = digest([SCHEMA, 'product', origin_network, origin_pin])
    previous = ''
    for i, row in enumerate(rows, 1):
        require(type(row) is dict and set(row) == {'product','revision','previous','manifest_pin','profiles_pin'}, 'revision fields')
        require(row['product'] == product and type(row['revision']) is int and row['revision'] == i and row['previous'] == previous, 'revision continuity')
        require(pin(row['manifest_pin']) and pin(row['profiles_pin']), 'revision pins')
        previous = digest([SCHEMA, 'revision', row])
    return {'product':product,'head':previous,'revision':len(rows),'history_pin':history_pin,'origin_authenticated':False,'upgrade_authorized':False}


def _amount(n):
    return type(n) is int and 0 <= n < 2**64


def review_automation(policy, policy_pin, events, events_pin, evidence, evidence_pin,
                      ledger, ledger_pin, observation, observation_pin):
    """Plan an entire bounded batch, or return no intents on guardian trip.
    Ledger is a detached, host-pinned candidate with global cumulative budget.
    Rule IDs must remain stable across revisions; same event/rule cannot replay.
    EVM-only event adapter for this study; no calldata or bridge execution.
    """
    for doc, p in ((policy,policy_pin),(events,events_pin),(evidence,evidence_pin),(ledger,ledger_pin),(observation,observation_pin)):
        _pinned(doc,p)
    require(type(policy) is dict and set(policy)=={'product','revision_head','chain','genesis','budget','rules'}, 'policy fields')
    product,head=policy['product'],policy['revision_head']
    require(pin(product) and pin(head) and type(policy['chain']) is str and re.fullmatch(r'[1-9][0-9]{0,77}',policy['chain']) and int(policy['chain'])<2**256, 'policy identity')
    require(type(policy['genesis']) is str and re.fullmatch(r'0x[0-9a-f]{64}',policy['genesis']) and _amount(policy['budget']), 'policy scope')
    rules=policy['rules']; require(type(rules) is list and 0<len(rules)<=64, 'rule bound')
    by_id={}
    for r in rules:
        require(type(r) is dict and set(r)=={'id','emitter','topic','target_fingerprint','fee'}, 'rule fields')
        require(name(r['id']) and r['id'] not in by_id and type(r['emitter']) is str and re.fullmatch(r'0x[0-9a-f]{40}',r['emitter']) and type(r['topic']) is str and re.fullmatch(r'0x[0-9a-f]{64}',r['topic']), 'rule selector')
        require(pin(r['target_fingerprint']) and _amount(r['fee']) and 0<r['fee']<=policy['budget'], 'rule fee or target')
        by_id[r['id']]=r
    require(type(ledger) is dict and set(ledger)=={'product','spent','consumed'} and ledger['product']==product and _amount(ledger['spent']), 'ledger fields')
    consumed=ledger['consumed'];require(type(consumed) is list and len(consumed)<=LIMIT and all(pin(v) for v in consumed) and consumed==sorted(set(consumed)), 'ledger keys')
    require(type(observation) is dict and set(observation)=={'product','revision_head','paused','target_fingerprints','divergence'}, 'guardian fields')
    require(observation['product']==product and type(observation['paused']) is bool and type(observation['divergence']) is bool, 'guardian scope')
    targets=observation['target_fingerprints'];require(type(targets) is dict and set(targets)==set(by_id) and all(pin(v) for v in targets.values()), 'guardian target coverage')
    require(type(events) is list and len(events)<=LIMIT and type(evidence) is dict and len(evidence)<=LIMIT and len(events)*len(rules)<=LIMIT*4, 'event batch bound')
    reasons=[]
    if observation['paused']:reasons.append('PRODUCT_PAUSED')
    if observation['divergence']:reasons.append('EVENT_DIVERGENCE')
    if observation['revision_head']!=head:reasons.append('STALE_PRODUCT_REVISION')
    if any(targets[k]!=r['target_fingerprint'] for k,r in by_id.items()):reasons.append('TARGET_CHANGED')
    if ledger['spent']>policy['budget']:reasons.append('BUDGET_EXCEEDED')
    seen=set(); used=set(consumed); spent=ledger['spent']; intents=[]
    for event in events:
        require(type(event) is dict, 'event fields')
        v=classify(event,evidence.get(event.get('event_id')))
        eid=v['event_id'];require(eid not in seen,'duplicate or divergent event');seen.add(eid)
        require((event['chain_id'],event['genesis_hash'])==(policy['chain'],policy['genesis']), 'foreign event')
        topics=event.get('topics');require(type(topics) is list and len(topics)<=4 and all(type(t) is str and re.fullmatch(r'0x[0-9a-f]{64}',t) for t in topics), 'event topics')
        if v['status']!='finalized':continue
        for key,r in sorted(by_id.items()):
            if event['address']!=r['emitter'] or not topics or topics[0]!=r['topic']:continue
            replay=digest([SCHEMA,'intent',product,key,eid])
            if replay in used:continue
            used.add(replay);spent+=r['fee']
            intents.append({'id':replay,'rule':key,'event':eid,'content_pin':v['content_sha256'],'target_fingerprint':r['target_fingerprint'],'fee_reservation':r['fee']})
    if spent>policy['budget']:reasons.append('BUDGET_EXCEEDED')
    if len(used)>LIMIT:reasons.append('LEDGER_CAPACITY')
    reasons=sorted(set(reasons));blocked=bool(reasons)
    candidate=ledger if blocked else {'product':product,'spent':spent,'consumed':sorted(used)}
    body={'schema':SCHEMA,'product':product,'policy_pin':policy_pin,'events_pin':events_pin,'evidence_pin':evidence_pin,'prior_ledger_pin':ledger_pin,'observation_pin':observation_pin,
          'status':'BLOCKED' if blocked else 'REVIEW_REQUIRED','reasons':reasons,'intents':[] if blocked else sorted(intents,key=lambda r:r['id']),
          'candidate_ledger':candidate,'candidate_ledger_pin':digest(candidate),'consensus_verified':False,'persistent_replay_protection':False,
          'execution_authorized':False,'settlement_authorized':False}
    return {'body':body,'report_sha256':digest(body)}
