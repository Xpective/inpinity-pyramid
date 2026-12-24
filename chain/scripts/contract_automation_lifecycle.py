"""V2 local proposal ledger with checkpoint-pinned writes and fee reconciliation.
No signing, broadcast, custody or chain proof verification. A trusted host must
supply the latest externally retained checkpoint and independently authenticate
all observations. Legacy V1 ledgers are not implicitly migrated or accepted.
"""
import json
from pathlib import Path
from contract_harmony import digest, require, pin
from contract_automation_ledger import transaction, validate_config, validate_delegation
from contract_product_guardian import review_automation, _amount, LIMIT

SCHEMA = 'inpinity.automation-ledger.study.v2'
MAX_JOURNAL = LIMIT * 8
TERMINAL = {'settled', 'failed', 'cancelled'}


def _json(value):
    return json.dumps(value, sort_keys=True, separators=(',', ':'))


def _report(config_pin, intents, journal):
    return digest([SCHEMA, config_pin, intents, journal])


def _transition(state, evidence, config):
    require(type(evidence) is dict and set(evidence) == {'id','product','chain','genesis','denom','kind','tx','fee','reference'}, 'transition fields')
    require(all(evidence[k] == config[k] for k in ('product','chain','genesis','denom')) and pin(evidence['reference']), 'transition evidence scope')
    kind, tx, fee = evidence['kind'], evidence['tx'], evidence['fee']
    require(_amount(fee) and fee <= state['reservation'], 'actual fee exceeds reservation')
    prior = state['status']
    allowed = {'reserved':{'approved','cancelled'}, 'approved':{'submitted','cancelled'},
               'submitted':{'unknown','confirmed','failed'}, 'unknown':{'confirmed','failed'},
               'confirmed':{'settled'}}
    require(type(kind) is str and kind in allowed.get(prior, set()), 'invalid lifecycle transition')
    if kind in ('approved','cancelled'):
        require(tx == '' and fee == 0, 'unexpected pre-submission fee or tx')
    elif kind == 'submitted':
        require(pin(tx) and fee == 0, 'submission identity')
    else:
        require(pin(tx) and tx == state['tx'], 'transaction identity mismatch')
        if kind == 'unknown':
            require(fee == 0, 'unknown transaction fee not proven')
        if kind == 'settled':
            require(fee == state['observed_fee'], 'settlement fee mismatch')
    return dict(state, status=kind, tx=tx, observed_fee=fee)


def _load(db, config, config_pin):
    require(db.execute('SELECT id,schema,config_pin FROM meta').fetchall() == [(1,SCHEMA,config_pin)], 'ledger schema or identity')
    raw = db.execute('SELECT id,body,body_pin FROM intents ORDER BY id LIMIT ?', (LIMIT+1,)).fetchall()
    require(len(raw)<=LIMIT, 'ledger capacity')
    intents, states = [], {}
    for key, body_json, body_pin in raw:
        body = json.loads(body_json)
        require(type(body) is dict and set(body)=={'id','rule','event','content_pin','target_fingerprint','fee_reservation','product','denom','policy_pin','delegation_pin'}, 'stored intent fields')
        require(pin(key) and body['id']==key and digest(body)==body_pin and body['product']==config['product'] and body['denom']==config['denom'], 'stored proposal mismatch')
        require(_amount(body['fee_reservation']) and body['fee_reservation']>0, 'reservation amount')
        intents.append(body)
        states[key] = {'status':'reserved','tx':'','observed_fee':0,'reservation':body['fee_reservation']}
    rows = db.execute('SELECT seq,body,body_pin FROM journal ORDER BY seq LIMIT ?', (MAX_JOURNAL+1,)).fetchall()
    require(len(rows)<=MAX_JOURNAL, 'journal capacity')
    journal, tx_owners = [], {}
    for i,(seq,body_json,body_pin) in enumerate(rows,1):
        ev = json.loads(body_json)
        require(seq==i and digest(ev)==body_pin and ev['id'] in states, 'journal integrity')
        state = _transition(states[ev['id']], ev, config)
        if state['tx']:
            owner = tx_owners.setdefault(state['tx'],ev['id'])
            require(owner==ev['id'], 'transaction reused by another action')
        states[ev['id']] = state
        journal.append(ev)
    held = sum(s['reservation'] for s in states.values() if s['status'] not in TERMINAL)
    paid = sum(s['observed_fee'] for s in states.values() if s['status'] in TERMINAL)
    require(held+paid<=config['budget'], 'budget conservation')
    ledger = {'product':config['product'],'spent':held+paid,'consumed':sorted(states)}
    return {'checkpoint':_report(config_pin,intents,journal),'ledger':ledger,'held':held,'paid':paid,
            'available':config['budget']-held-paid,'states':states,'journal_count':len(journal),
            'execution_authorized':False,'settlement_authorized':False,'custody_verified':False}


def _checked(db, config, config_pin, expected_checkpoint):
    state = _load(db,config,config_pin)
    require(pin(expected_checkpoint) and state['checkpoint']==expected_checkpoint, 'external checkpoint mismatch: recovery required')
    return state


def initialize_v2(path, config, config_pin):
    validate_config(config,config_pin)
    with Path(path).open('xb'):
        pass
    with transaction(path) as db:
        db.execute('CREATE TABLE meta (id INTEGER PRIMARY KEY CHECK(id=1), schema TEXT NOT NULL, config_pin TEXT NOT NULL)')
        db.execute('CREATE TABLE intents (id TEXT PRIMARY KEY, body TEXT NOT NULL, body_pin TEXT NOT NULL)')
        db.execute('CREATE TABLE journal (seq INTEGER PRIMARY KEY, body TEXT NOT NULL, body_pin TEXT NOT NULL)')
        db.execute('INSERT INTO meta VALUES (1,?,?)',(SCHEMA,config_pin))
        return _load(db,config,config_pin)


def inspect(path, config, config_pin, expected_checkpoint):
    validate_config(config,config_pin)
    with transaction(path) as db:
        return _checked(db,config,config_pin,expected_checkpoint)


def reserve_v2(path, config, config_pin, expected_checkpoint, policy, policy_pin,
               events, events_pin, evidence, evidence_pin, observation, observation_pin,
               delegation, delegation_pin, delegate, now):
    validate_config(config,config_pin)
    validate_delegation(delegation,delegation_pin,policy,config,now)
    require(delegate==delegation['delegate'], 'delegate mismatch')
    require(all(policy[k]==config[k] for k in ('product','chain','genesis','budget')), 'policy budget scope')
    with transaction(path) as db:
        prior=_checked(db,config,config_pin,expected_checkpoint)
        ledger=prior['ledger']
        body=review_automation(policy,policy_pin,events,events_pin,evidence,evidence_pin,ledger,digest(ledger),observation,observation_pin)['body']
        intents=body['intents']
        require(all(delegation['rules'].get(r['rule'])==r['target_fingerprint'] for r in intents), 'undelegated rule or target')
        require(sum(r['fee_reservation'] for r in intents)<=delegation['max_batch_fee'], 'delegation batch budget')
        for r in intents:
            record=dict(r,product=config['product'],denom=config['denom'],policy_pin=policy_pin,delegation_pin=delegation_pin)
            db.execute('INSERT INTO intents VALUES (?,?,?)',(r['id'],_json(record),digest(record)))
        final=_load(db,config,config_pin)
        require(final['ledger']==body['candidate_ledger'], 'reservation reconciliation')
        return dict(final,status=body['status'],reasons=body['reasons'],new_proposals=len(intents))


def advance(path, config, config_pin, expected_checkpoint, evidence, evidence_pin, *, _test_fail=False):
    """Record an externally authenticated observation, not an execution command.
    Unknown submission outcomes keep all reserved fees. Terminal outcomes keep
    replay markers forever within the bounded ledger. No automatic retries.
    """
    validate_config(config,config_pin)
    require(pin(evidence_pin) and digest(evidence)==evidence_pin, 'transition evidence pin')
    with transaction(path) as db:
        prior=_checked(db,config,config_pin,expected_checkpoint)
        require(evidence['id'] in prior['states'], 'unknown intent')
        _transition(prior['states'][evidence['id']],evidence,config)
        db.execute('INSERT INTO journal VALUES (?,?,?)',(prior['journal_count']+1,_json(evidence),evidence_pin))
        if _test_fail:
            raise RuntimeError('injected lifecycle failure')
        return _load(db,config,config_pin)
