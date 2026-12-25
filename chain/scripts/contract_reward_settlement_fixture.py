"""Atomic synthetic settlement in the existing library. Never a token ledger.
The host retains the checkpoint independently, authenticates claims and budgets.
No native balances, actual payout, mint, or public export.
"""
import json
from collections import Counter
from contract_community_library import _connection, _json, _int
from contract_community_intelligence import _ready
from contract_community_reward_router import review, _rows
from contract_harmony import digest, pin, require
from contract_bundle_reward_term import review_terms, REUSE

SCHEMA='inpinity.community-settlement.fixture.v1'
LIMIT=1024


def initialize(path, funding, expected):
    require(type(funding) is dict and set(funding)=={'schema','denom','amount','evidence'} and funding['schema']==SCHEMA and funding['denom']=='test-uinpi' and _int(funding['amount'],1) and pin(funding['evidence']) and pin(expected) and digest(funding)==expected,'synthetic funding')
    with _connection(path,True) as c:
        _ready(c)
        c.execute('CREATE TABLE settlement_fixture_config(id INTEGER PRIMARY KEY CHECK(id=1), doc TEXT NOT NULL, pin TEXT NOT NULL)')
        c.execute('CREATE TABLE settlement_fixture_claims(work TEXT PRIMARY KEY, evidence TEXT UNIQUE NOT NULL, epoch TEXT NOT NULL, doc TEXT NOT NULL, pin TEXT NOT NULL)')
        c.execute('INSERT INTO settlement_fixture_config VALUES(1,?,?)',(_json(funding),expected))
        return _state(c,expected)


def _state(c, funding_pin):
    r=c.execute('SELECT doc,pin FROM settlement_fixture_config WHERE id=1').fetchone()
    require(r is not None and pin(funding_pin) and r['pin']==funding_pin,'funding identity')
    f=json.loads(r['doc']);require(_json(f)==r['doc'] and digest(f)==funding_pin and f['schema']==SCHEMA and f['denom']=='test-uinpi' and _int(f['amount'],1),'funding integrity')
    rows=c.execute('SELECT * FROM settlement_fixture_claims ORDER BY work LIMIT ?', (LIMIT+1,)).fetchall()
    require(len(rows)<=LIMIT,'settlement fixture capacity')
    entries=[];balances=Counter()
    for row in rows:
        d=json.loads(row['doc']);claim=d['claim']
        require(_json(d)==row['doc'] and digest(d)==row['pin'] and set(d)=={'epoch','claim','as_of','term'} and _int(d['as_of'],1) and ((d['term'] is not None)==(claim['channel'] in REUSE)) and d['epoch']==row['epoch'] and claim['work']==row['work'] and claim['evidence']==row['evidence'] and _int(claim['amount'],1),'settlement row integrity')
        balances[claim['beneficiary']]+=claim['amount'];entries.append(d)
    paid=sum(balances.values());require(paid<=f['amount'],'fixture funding exhausted')
    return dict(checkpoint=digest([SCHEMA,funding_pin,entries]),entries=entries,balances=dict(balances),paid=paid,remaining=f['amount']-paid,denom='test-uinpi',payment_authorized=False,mint_authorized=False,public_export_authorized=False)


def inspect(path,funding_pin,expected):
    with _connection(path) as c:
        s=_state(c,funding_pin);require(s['checkpoint']==expected,'stale settlement checkpoint');return s


def settle(path,funding_pin,expected,epoch,existing_head,policy,policy_pin,claims,claims_pin,term_attestation,term_pin):
    require(type(claims) is list and 0<len(claims)<=LIMIT and pin(claims_pin) and digest(claims)==claims_pin,'claim pin')
    require(all(type(q) is dict and set(q)=={'work','evidence','channel','beneficiary','reviewer','amount'} and pin(q['work']) and pin(q['evidence']) and type(q['channel']) is str and _int(q['amount'],1) for q in claims),'claim fields')
    require(len({q['work'] for q in claims})==len(claims) and len({q['evidence'] for q in claims})==len(claims),'duplicate batch')
    with _connection(path,True) as c:
        s=_state(c,funding_pin);require(pin(expected) and s['checkpoint']==expected,'stale settlement checkpoint')
        prior=s['entries'];now,terms,claims=review_terms(c,prior,claims,term_attestation,term_pin,epoch);require(len(prior)+len(claims)<=LIMIT,'settlement fixture capacity')
        work={d['claim']['work'] for d in prior};evidence={d['claim']['evidence'] for d in prior}
        # The writer lock excludes concurrent catalogue or epoch changes while
        # the existing V22 read-only router reads the committed SQL snapshot.
        require(type(policy) is dict and isinstance(policy.get('legacy_actions'),dict),'legacy map')
        require(not work.intersection(policy['legacy_actions'].values()) and not evidence.intersection(r['evidence'] for r in _rows(c)),'prior fixture claim collides with public ledger')
        same=[d['claim'] for d in prior if d['epoch']==epoch]
        combined=same+claims
        review(path,epoch,existing_head,policy,policy_pin,combined,digest(combined))
        require(all(q['work'] not in work and q['evidence'] not in evidence for q in claims),'cross-epoch replay')
        require(sum(q['amount'] for q in claims)<=s['remaining'],'synthetic funding exhausted')
        for claim in claims:
            d=dict(epoch=epoch,claim=claim,as_of=now,term=terms.get(claim['work']))
            c.execute('INSERT INTO settlement_fixture_claims VALUES(?,?,?,?,?)',(claim['work'],claim['evidence'],epoch,_json(d),digest(d)))
        return _state(c,funding_pin)
