"""Local SQLite proposal ledger. No wallet, signer, escrow custody or execution.
Host must authenticate policy, delegation, time and event evidence independently.
Only a trusted local operator may access the database. Not a consensus store.
"""
import sqlite3
import json
import re
from contextlib import contextmanager
from pathlib import Path
from contract_harmony import digest, require, pin, name
from contract_product_guardian import review_automation, _amount, LIMIT

SCHEMA = 'inpinity.automation-ledger.study.v1'


def validate_config(config, expected):
    require(type(config) is dict and set(config) == {'product','chain','genesis','denom','budget'}, 'budget configuration fields')
    require(pin(expected) and digest(config) == expected and pin(config['product']), 'configuration pin')
    require(type(config['chain']) is str and re.fullmatch(r'[1-9][0-9]{0,77}',config['chain']) and int(config['chain'])<2**256 and type(config['genesis']) is str and re.fullmatch(r'0x[0-9a-f]{64}',config['genesis']) and name(config['denom']), 'budget scope')
    require(_amount(config['budget']), 'budget amount')


@contextmanager
def transaction(path):
    db = sqlite3.connect(Path(path).resolve().as_uri()+'?mode=rw', uri=True, timeout=10, isolation_level=None)
    try:
        db.execute('PRAGMA synchronous=FULL')
        db.execute('BEGIN IMMEDIATE')
        yield db
        db.execute('COMMIT')
    except BaseException:
        if db.in_transaction:
            db.execute('ROLLBACK')
        raise
    finally:
        db.close()


def initialize(path, config, config_pin):
    """Explicit one-time initialization, never silently recreate a missing ledger."""
    validate_config(config, config_pin)
    with Path(path).open('xb'):
        pass
    # A failed initialization leaves a file that cannot be reused implicitly.
    with transaction(path) as db:
        db.execute('CREATE TABLE meta (id INTEGER PRIMARY KEY CHECK(id=1), schema TEXT NOT NULL, config_pin TEXT NOT NULL)')
        db.execute('CREATE TABLE intents (id TEXT PRIMARY KEY, body TEXT NOT NULL, body_pin TEXT NOT NULL)')
        db.execute('INSERT INTO meta VALUES (1,?,?)', (SCHEMA, config_pin))


def _read(db, config, config_pin):
    require(db.execute('SELECT id,schema,config_pin FROM meta').fetchall() == [(1,SCHEMA,config_pin)], 'ledger identity')
    rows = db.execute('SELECT id,body,body_pin FROM intents ORDER BY id LIMIT ?', (LIMIT+1,)).fetchall()
    require(len(rows)<=LIMIT, 'ledger capacity')
    spent = 0
    for key, raw, body_pin in rows:
        body = json.loads(raw)
        require(pin(key) and digest(body)==body_pin and body['id']==key and body['product']==config['product'] and body['denom']==config['denom'], 'stored proposal mismatch')
        require(_amount(body['fee_reservation']) and body['fee_reservation']>0, 'stored reservation amount')
        spent += body['fee_reservation']
    require(spent<=config['budget'], 'stored budget exceeded')
    return {'product':config['product'],'spent':spent,'consumed':[r[0] for r in rows]}


def validate_delegation(delegation, expected, policy, config, now):
    require(type(delegation) is dict and set(delegation)=={'product','policy_pin','delegate','not_before','expires','denom','max_batch_fee','rules','revoked'}, 'delegation fields')
    require(pin(expected) and digest(delegation)==expected and delegation['product']==config['product'] and delegation['policy_pin']==digest(policy), 'delegation scope')
    require(name(delegation['delegate']) and delegation['denom']==config['denom'] and delegation['revoked'] is False, 'delegation inactive or wrong denomination')
    require(all(_amount(v) for v in (now,delegation['not_before'],delegation['expires'],delegation['max_batch_fee'])) and delegation['not_before']<=now<delegation['expires'], 'delegation time')
    rules=delegation['rules']
    require(type(rules) is dict and 0<len(rules)<=64 and all(name(k) and pin(v) for k,v in rules.items()), 'delegation rules')


def reserve(path, config, config_pin, policy, policy_pin, events, events_pin, evidence, evidence_pin,
            observation, observation_pin, delegation, delegation_pin, delegate, now, *, _test_fail_after=None):
    """Serialize reads and proposed reservations in one local DB transaction.
    Delegation restricts proposals only; no calldata, method or signing authority.
    The trusted host supplies current delegation and time. No release/settlement.
    """
    validate_config(config, config_pin)
    require(Path(path).is_file(), 'ledger missing')
    validate_delegation(delegation, delegation_pin, policy, config, now)
    require(delegate==delegation['delegate'], 'delegate mismatch')
    require(all(policy[k]==config[k] for k in ('product','chain','genesis','budget')), 'policy budget scope')
    with transaction(path) as db:
        prior=_read(db,config,config_pin)
        body=review_automation(policy,policy_pin,events,events_pin,evidence,evidence_pin,prior,digest(prior),observation,observation_pin)['body']
        intents=body['intents']
        require(all(delegation['rules'].get(r['rule'])==r['target_fingerprint'] for r in intents), 'undelegated rule or target')
        require(sum(r['fee_reservation'] for r in intents)<=delegation['max_batch_fee'], 'delegation batch budget')
        for i,r in enumerate(intents,1):
            record=dict(r,product=config['product'],denom=config['denom'],policy_pin=policy_pin,delegation_pin=delegation_pin)
            db.execute('INSERT INTO intents VALUES (?,?,?)',(r['id'],json.dumps(record,sort_keys=True,separators=(',',':')),digest(record)))
            if _test_fail_after==i:
                raise RuntimeError('injected transaction failure')
        final=_read(db,config,config_pin)
        require(final==body['candidate_ledger'], 'reservation reconciliation')
        return {'status':body['status'],'reasons':body['reasons'],'new_proposals':len(intents),'ledger':final,'denom':config['denom'], 'available':config['budget']-final['spent'],'local_persistence':True,'custody_verified':False,'execution_authorized':False,'settlement_authorized':False}
