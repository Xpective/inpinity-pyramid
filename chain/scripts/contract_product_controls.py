"""Offline security, logic and governance reviews. No execution or authority.
Pins bind declarations, not identities, signatures, audit truth or chain state.
"""
import re
from contract_harmony import digest, require, pin, name, review_links
from contract_product_lifecycle import _graph, _pinned

SCHEMA = 'inpinity.product-controls.study.v1'
ACTIONS = ('replace-component', 'upgrade-contract', 'change-fee', 'enable-feature')
LIMIT = 1024


def security_passport(components, dependencies, profiles, profiles_pin, records, records_pin):
    fps = review_links(components, dependencies, profiles, profiles_pin, [])['body']['fingerprints']
    require(type(records) is dict and set(records) == set(fps), 'passport coverage')
    _pinned(records, records_pin)
    results = []
    for key in sorted(fps):
        row = records[key]
        require(type(row) is dict and set(row) == {'fingerprint','audit_pins','risks','roles','previous'}, 'passport fields')
        require(row['fingerprint'] == fps[key], 'stale passport')
        require(row['previous'] == '' or pin(row['previous']), 'passport predecessor')
        audits, risks, roles = row['audit_pins'], row['risks'], row['roles']
        require(type(audits) is list and len(audits) <= 64 and all(pin(x) for x in audits) and audits == sorted(set(audits)), 'audit references')
        require(type(risks) is list and len(risks) <= 64 and all(x in ('critical','high','medium','low','unknown') for x in risks) and risks == sorted(set(risks)), 'risk declarations')
        require(type(roles) is list and len(roles) <= 64 and all(name(x) for x in roles) and roles == sorted(set(roles)), 'role declarations')
        status = 'BLOCKED_DECLARED_RISK' if set(risks) & {'critical','high','unknown'} else 'REVIEW_REQUIRED'
        results.append({'component':key,'fingerprint':fps[key],'passport_pin':digest([SCHEMA,'passport',key,row]),'status':status})
    body = {'schema':SCHEMA,'records_pin':records_pin,'profiles_pin':profiles_pin,'passports':results,
            'audit_verified':False,'role_verified':False,'history_verified':False,'security_certified':False,'execution_authorized':False}
    return {'body':body,'report_sha256':digest(body)}


def _value(port, value):
    kind = port['type']
    if kind == 'bool':
        require(type(value) is bool, 'boolean fixture required')
        return value
    require(kind in ('uint256','int256') and type(value) is str and len(value)<=79 and re.fullmatch(r'0|-?[1-9][0-9]*',value), 'canonical integer fixture required')
    v = int(value)
    require((0 <= v < 2**256) if kind=='uint256' else (-2**255 <= v < 2**255), 'integer fixture overflow')
    return v


def review_logic(components, dependencies, profiles, profiles_pin, links, plan, plan_pin, fixture, fixture_pin):
    harmony = review_links(components, dependencies, profiles, profiles_pin, links)
    require(type(plan) is dict and set(plan)=={'harmony_pin','nodes','guards'} and plan['harmony_pin']==harmony['report_sha256'], 'logic identity')
    _pinned(plan,plan_pin)
    nodes,guards=plan['nodes'],plan['guards']
    require(type(nodes) is list and 0<len(nodes)<=LIMIT and all(type(k) is str and k in profiles for k in nodes) and nodes==sorted(set(nodes)), 'logic nodes')
    order,parents=_graph(nodes,links)
    require(type(guards) is list and len(guards)<=LIMIT,'guard limit')
    bound={(r['target'],r['input']):(r['source'],r['output']) for r in links}
    checks={}
    for row in guards:
        require(type(row) is dict and set(row)=={'target','input','operator','value'}, 'guard fields')
        k,inp,op=row['target'],row['input'],row['operator']
        require((k,inp) in bound and (k,inp) not in checks and op in ('eq','gte','lte'), 'unbound or duplicate guard')
        port=profiles[k]['inputs'][inp]
        require(port['type']!='bool' or op=='eq', 'boolean comparison')
        checks[k,inp]=(op,_value(port,row['value']))
    require(type(fixture) is dict and set(fixture)=={'plan_pin','outcomes','outputs'} and fixture['plan_pin']==plan_pin,'fixture identity')
    _pinned(fixture,fixture_pin)
    outcomes,outputs=fixture['outcomes'],fixture['outputs']
    require(type(outcomes) is dict and set(outcomes)==set(nodes) and all(v in ('ok','revert','unavailable') for v in outcomes.values()),'fixture outcomes')
    require(type(outputs) is dict and set(outputs)==set(nodes),'fixture output coverage')
    required={k:set() for k in nodes}
    for key in checks:
        a,out=bound[key];required[a].add(out)
    for k in nodes:
        require(type(outputs[k]) is dict and set(outputs[k])==(required[k] if outcomes[k]=='ok' else set()),'guard output coverage')
        for out,value in outputs[k].items():_value(profiles[k]['outputs'][out],value)
    results={}
    for k in order:
        status='FIXTURE_'+outcomes[k].upper()
        if any(results[p]!='FIXTURE_OK' for p in parents[k]):status='BLOCKED_BY_PARENT'
        else:
            for key,(op,want) in checks.items():
                if key[0]!=k:continue
                a,out=bound[key];got=_value(profiles[a]['outputs'][out],outputs[a][out])
                if not {'eq':got==want,'gte':got>=want,'lte':got<=want}[op]:status='CONDITION_FALSE';break
        results[k]=status
    body={'schema':SCHEMA,'plan_pin':plan_pin,'fixture_pin':fixture_pin,'results':[{'component':k,'status':results[k]} for k in order],
          'scenario_complete':all(v=='FIXTURE_OK' for v in results.values()),'vm_executed':False,'execution_authorized':False}
    return {'body':body,'report_sha256':digest(body)}


def review_governance(policy, policy_pin, proposal, proposal_pin, endorsements, endorsements_pin, now):
    """Check a declared approval scenario only; no signature or nonce consumption."""
    require(type(policy) is dict and set(policy)=={'product_pin','members','rules'} and pin(policy['product_pin']), 'policy fields')
    _pinned(policy,policy_pin)
    members,rules=policy['members'],policy['rules']
    require(type(members) is list and 0<len(members)<=64 and all(name(m) for m in members) and members==sorted(set(members)), 'member labels')
    require(type(rules) is dict and set(rules)==set(ACTIONS),'action rules')
    for r in rules.values():
        require(type(r) is dict and set(r)=={'threshold','delay'} and type(r['threshold']) is int and 1<=r['threshold']<=len(members) and type(r['delay']) is int and 1<=r['delay']<=365*86400,'rule bounds')
    require(type(proposal) is dict and set(proposal)=={'policy_pin','product_pin','action','change_pin','nonce','created','expires'},'proposal fields')
    _pinned(proposal,proposal_pin)
    require(proposal['policy_pin']==policy_pin and proposal['product_pin']==policy['product_pin'] and proposal['action'] in ACTIONS and pin(proposal['change_pin']) and pin(proposal['nonce']),'proposal scope')
    start,end=proposal['created'],proposal['expires']
    require(all(type(x) is int and 0<=x<2**63 for x in (start,end,now)) and start<=now and start<end and end-start<=365*86400,'proposal time')
    require(type(endorsements) is list and len(endorsements)<=len(members),'endorsement count')
    _pinned(endorsements,endorsements_pin)
    seen=set();times=[]
    for row in endorsements:
        require(type(row) is dict and set(row)=={'member','proposal_pin','at'} and row['member'] in members and row['member'] not in seen and row['proposal_pin']==proposal_pin,'endorsement identity')
        require(type(row['at']) is int and start<=row['at']<=now and row['at']<end,'endorsement time')
        seen.add(row['member']);times.append(row['at'])
    rule=rules[proposal['action']];threshold=rule['threshold']
    ready_at=sorted(times)[threshold-1]+rule['delay'] if len(times)>=threshold else None
    status='EXPIRED' if now>=end else 'INSUFFICIENT_DECLARATIONS' if ready_at is None else 'TIMELOCK_PENDING' if now<ready_at else 'DECLARED_THRESHOLD_MET'
    body={'schema':SCHEMA,'proposal_pin':proposal_pin,'policy_pin':policy_pin,'status':status,'declared_count':len(seen),'ready_at':ready_at,
          'signatures_verified':False,'replay_protection_installed':False,'clock_authenticated':False,'execution_authorized':False,'upgrade_authorized':False}
    return {'body':body,'report_sha256':digest(body)}
