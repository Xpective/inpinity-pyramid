"""Detached routing and cross-chain workflow review. No execution or signing."""
from contract_harmony import digest, require, pin, name
from contract_product_guardian import _amount
from contract_transaction_bridge import _scope, _identity, review_transaction

SCHEMA = 'inpinity.workflow-router.study.v1'
ADAPTERS = {'cosmos':'cosmos-module-v1','evm':'evm-contract-v1','solana':'solana-program-v1'}


def route_plan(plan, plan_pin, policy, policy_pin):
    require(type(plan) is dict and set(plan)=={'id','product','network','tx','target','target_fingerprint','call_pin','effect_pin','fee_asset','fee_limit'}, 'plan fields')
    require(pin(plan_pin) and digest(plan)==plan_pin and all(pin(plan[k]) for k in ('id','product','target_fingerprint','call_pin','effect_pin','fee_asset')) and _amount(plan['fee_limit']), 'plan identity')
    family = _scope(plan['network']); _identity(family,plan['tx'],plan['target'])
    require(type(policy) is dict and set(policy)=={'product','network','target','target_fingerprint','calls','fee_asset','fee_cap','enabled'} and pin(policy_pin) and digest(policy)==policy_pin,'policy identity')
    require(all(policy[k]==plan[k] for k in ('product','network','target','target_fingerprint','fee_asset')) and policy['enabled'] is True,'route scope disabled or mismatched')
    calls=policy['calls']
    require(type(calls) is list and 0<len(calls)<=64 and all(pin(c) for c in calls) and len(set(calls))==len(calls) and plan['call_pin'] in calls,'call not allowed')
    require(_amount(policy['fee_cap']) and plan['fee_limit']<=policy['fee_cap'],'fee cap')
    return {'adapter':ADAPTERS[family],'plan_pin':plan_pin,'policy_pin':policy_pin,'execution_authorized':False}


def review_workflow(workflow, workflow_pin, policies, policies_pin, observations, observations_pin, now):
    """Linear bounded saga study. Cross-network evidence is host-pinned, not verified here.
    No retries, compensation execution, atomicity or real deadline authentication.
    """
    require(type(workflow) is dict and set(workflow)=={'product','steps'} and pin(workflow['product']) and pin(workflow_pin) and digest(workflow)==workflow_pin,'workflow identity')
    require(type(policies) is dict and pin(policies_pin) and digest(policies)==policies_pin and type(observations) is dict and pin(observations_pin) and digest(observations)==observations_pin and _amount(now),'host inputs')
    steps=workflow['steps']; require(type(steps) is list and 0<len(steps)<=64,'workflow bound')
    seen=set(); txs=set(); identities=set(); prev=None; compensation_ids=set()
    for step in steps:
        require(type(step) is dict and set(step)=={'id','plan','deadline','bridge_pin','compensation'},'step fields')
        sid=step['id']; require(name(sid) and sid not in seen and sid in policies and _amount(step['deadline']) and step['deadline']>0,'step identity')
        p=step['plan']; route_plan(p,digest(p),policies[sid],digest(policies[sid]))
        require(p['product']==workflow['product'] and p['id'] not in txs,'product or duplicate plan')
        identity=(digest(p['network']),p['tx'])
        require(identity not in identities,'duplicate transaction identity')
        identities.add(identity); txs.add(p['id']); seen.add(sid)
        cross=prev is not None and prev['plan']['network']!=p['network']
        require(pin(step['bridge_pin']) if cross else step['bridge_pin']=='','network boundary')
        if prev is not None: require(step['deadline']>=prev['deadline'],'deadline order')
        c=step['compensation']; require(c is None or pin(c),'compensation plan pin')
        if c is not None:
            require(c not in compensation_ids,'duplicate compensation'); compensation_ids.add(c)
        prev=step
    require(set(policies)==seen and set(observations)<=seen,'unexpected step reference')
    results=[]; stopped=False; prev=None
    for step in steps:
        sid=step['id']; p=step['plan']; obs=observations.get(sid)
        if stopped:
            require(obs is None,'observation after blocked step'); status='BLOCKED'
        elif obs is None:
            status='DEADLINE_EXCEEDED_AWAITING_EVIDENCE' if now>=step['deadline'] else 'AWAITING_EVIDENCE'; stopped=True
        else:
            require(type(obs) is dict and set(obs)=={'state','receipt','receipt_pin','bridge_pin'},'observation fields')
            require(obs['bridge_pin']==step['bridge_pin'],'bridge evidence mismatch')
            if obs['state']=='unknown':
                require(obs['receipt'] is None and obs['receipt_pin']=='','unknown has no receipt');status='UNKNOWN_HOLD';stopped=True
            else:
                require(obs['state']=='resolved','observation state')
                result=review_transaction(p,digest(p),obs['receipt'],obs['receipt_pin'])
                status='RECEIPT_MATCH' if result['status']=='success' else 'FAILED_MATCH';stopped=status=='FAILED_MATCH'
        results.append({'id':sid,'status':status})
        prev=step
    # Only propose explicitly declared compensation for previously successful
    # steps after a matched failure. Never compensate an unresolved submission.
    compensation=[]
    if any(r['status']=='FAILED_MATCH' for r in results):
        compensation=[s['compensation'] for s,r in reversed(list(zip(steps,results))) if r['status']=='RECEIPT_MATCH' and s['compensation'] is not None]
    return {'schema':SCHEMA,'workflow_pin':workflow_pin,'results':results,'compensation_review_pins':compensation,'atomicity_verified':False,'execution_authorized':False,'settlement_authorized':False}
