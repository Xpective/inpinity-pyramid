"""Read-only V26 review on the existing public catalogue and fixture ledger.
External pins must be retained/authenticated independently; no payout authority.
"""
import json
from contract_community_library import _connection, _int
from contract_community_intelligence import _dna, _revision
from contract_knowledge_legacy import copy_review
from contract_reward_settlement_fixture import _state
from contract_community_reward_router import _rows, SCHEMA as ROUTER
from contract_harmony import digest, pin, require

SCHEMA='inpinity.production-guardian.study.v1'


def attribution(path, publication, evidence, expected):
    """Suggest a priority family, never override the V25 settlement freeze.
    Host authenticates all origin heights and independent review evidence.
    A later equal fingerprint alone does not establish copying or ownership.
    """
    require(type(evidence) is dict and set(evidence)=={'publication','origins','review_evidence'} and evidence['publication']==publication and pin(evidence['review_evidence']) and pin(expected) and digest(evidence)==expected,'attribution evidence')
    with _connection(path) as c:
        report=copy_review(c,publication)
        families={report['family'],*(r['root'] for r in report['conflicts'])}
        origins=evidence['origins']
        require(type(origins) is dict and set(origins)==families,'complete conflicting family coverage')
        for root,entry in origins.items():
            require(type(entry) is dict and set(entry)=={'height','network','genesis','receipt'} and _int(entry['height'],1) and all(pin(entry[k]) for k in ('network','genesis','receipt')),'origin evidence')
            _revision(c,root);require(_dna(c,root)['root']==root,'root mismatch')
        require(len({(v['network'],v['genesis']) for v in origins.values()})==1 and len({v['receipt'] for v in origins.values()})==len(origins),'same-chain distinct origin receipts')
        first=min(v['height'] for v in origins.values());earliest=sorted(k for k,v in origins.items() if v['height']==first)
        priority=earliest[0] if len(earliest)==1 else None
        body=dict(schema=SCHEMA,publication=publication,priority_family=priority,conflicts=report['conflicts'],evidence_pin=expected,copy_review_pin=digest(report),status='INDEPENDENT_REVIEW_REQUIRED',semantic_equivalence_proven=False,reward_override_authorized=False)
        return dict(body=body,report_sha256=digest(body))


def sustainability(path, funding_pin, checkpoint, policy, expected):
    """One read snapshot; proposed adaptive ceiling, not a balance reservation.
    Reserve is explicit synthetic base units, never an assumed future inflow.
    Existing legacy proposals and other commitments are conservatively reserved.
    """
    require(type(policy) is dict and set(policy)=={'epoch','existing_head','reserve','other_commitments','max_new_budget','forecast_uses','budget_evidence'} and pin(policy['existing_head']) and pin(policy['budget_evidence']) and pin(expected) and digest(policy)==expected and all(_int(policy[k]) for k in ('reserve','other_commitments','max_new_budget')) and _int(policy['forecast_uses'],1),'sustainability policy')
    with _connection(path) as c:
        s=_state(c,funding_pin);require(pin(checkpoint) and s['checkpoint']==checkpoint,'stale settlement checkpoint')
        rows=_rows(c);require(digest([ROUTER,'existing',rows])==policy['existing_head'],'stale proposal snapshot')
        ep=c.execute('SELECT policy,policy_pin FROM epochs WHERE epoch=?',(policy['epoch'],)).fetchone();require(ep is not None,'unknown epoch')
        p=json.loads(ep['policy']);require(digest(p)==ep['policy_pin'] and p['denom']=='uinpi','epoch integrity')
        legacy=sum(r['amount'] for r in rows);epoch_legacy=sum(r['amount'] for r in rows if r['epoch']==policy['epoch'])
        epoch_paid=sum(d['claim']['amount'] for d in s['entries'] if d['epoch']==policy['epoch'])
        obligations=legacy+policy['reserve']+policy['other_commitments']
        free=max(0,s['remaining']-obligations)
        epoch_free=max(0,p['budget']-epoch_legacy-epoch_paid)
        cap=min(free,epoch_free,policy['max_new_budget'])
        base=min(p['per_use'],cap//policy['forecast_uses'])
        body=dict(schema=SCHEMA,denom=s['denom'],checkpoint=checkpoint,policy_pin=expected,remaining=s['remaining'],reserved_review_units=obligations,shortfall=max(0,obligations-s['remaining']),epoch_remaining=epoch_free,proposed_budget=cap,proposed_base_per_use=base,status='REVIEW_ONLY' if base>0 else 'PAUSE_NEW_REWARDS',payment_authorized=False,reservation_authorized=False,mint_authorized=False)
        return dict(body=body,report_sha256=digest(body))
