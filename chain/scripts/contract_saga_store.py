"""One immutable workflow per local SQLite journal, no executor or signer.
Trusted external latest head and evidence pins are host inputs. A successful
SQLite commit does not publish an external checkpoint; disagreement halts.
"""
import json
import sqlite3
from contextlib import closing
from pathlib import Path
from contract_harmony import digest, require, pin
from contract_workflow_router import review_workflow
from contract_bridge_gateway import review_bridge_inputs

SCHEMA = 'inpinity.saga-journal.study.v1'
MAX_REVISIONS = 256
MAX_BYTES = 2 * 1024 * 1024


def _encode(value):
    raw = json.dumps(value, sort_keys=True, separators=(',', ':'), ensure_ascii=True, allow_nan=False)
    require(len(raw) <= MAX_BYTES, 'saga record bound')
    return raw


def _decode(raw):
    require(type(raw) is str and len(raw) <= MAX_BYTES, 'saga record bound')
    value = json.loads(raw)
    require(_encode(value) == raw, 'noncanonical saga record')
    return value


def _config(workflow, policies):
    return digest([SCHEMA, workflow, policies])


def _review(workflow, policies, snapshot):
    require(type(snapshot) is dict and set(snapshot) == {'now','observations','bridges','trusted_receipts','trusted_bridges'}, 'saga snapshot fields')
    o = snapshot['observations']
    report = review_workflow(workflow, digest(workflow), policies, digest(policies), o, digest(o), snapshot['now'])
    bridge = review_bridge_inputs(workflow, o, snapshot['bridges'], snapshot['trusted_receipts'], snapshot['trusted_bridges'])
    return report, bridge


def _advance(old, new):
    require(new['now'] >= old['now'], 'saga clock regressed')
    for key, prior in old['observations'].items():
        require(key in new['observations'], 'observation removed')
        current = new['observations'][key]
        require(current == prior or (prior['state'] == 'unknown' and current['state'] == 'resolved' and prior['bridge_pin'] == current['bridge_pin']), 'immutable observation changed')
    for field in ('bridges','trusted_bridges','trusted_receipts'):
        require(all(new[field].get(k) == v for k,v in old[field].items()), 'historical evidence changed')
    require(new != old, 'no saga change')


def _head(config, sequence, previous, snapshot):
    return {'sequence': sequence, 'head': digest([SCHEMA, config, sequence, previous, snapshot])}


def _connect(path):
    return sqlite3.connect(Path(path).resolve().as_uri()+'?mode=rw', uri=True, timeout=10)


def create_saga(path, workflow, policies, now):
    initial = {'now':now,'observations':{},'bridges':{},'trusted_receipts':{},'trusted_bridges':{}}
    _review(workflow, policies, initial)
    config = _config(workflow, policies)
    head = _head(config, 0, '', initial)
    with Path(path).open('xb'): pass
    with closing(_connect(path)) as db, db:
        db.execute('BEGIN IMMEDIATE')
        db.execute('CREATE TABLE config(pin TEXT NOT NULL)')
        db.execute('INSERT INTO config VALUES (?)', (config,))
        db.execute('CREATE TABLE journal(seq INTEGER PRIMARY KEY, snapshot TEXT NOT NULL, head TEXT NOT NULL)')
        db.execute('INSERT INTO journal VALUES (?,?,?)', (0,_encode(initial),head['head']))
    return head


def _read(db, workflow, policies, trusted_head):
    config = _config(workflow, policies)
    require(type(trusted_head) is dict and set(trusted_head) == {'sequence','head'} and type(trusted_head['sequence']) is int and 0 <= trusted_head['sequence'] < MAX_REVISIONS and pin(trusted_head['head']), 'trusted saga head')
    require(db.execute('SELECT pin FROM config LIMIT 2').fetchall() == [(config,)], 'saga config mismatch')
    previous, old = '', None
    rows = db.execute('SELECT seq,snapshot,head FROM journal ORDER BY seq LIMIT ?', (MAX_REVISIONS+1,))
    count = 0
    for seq,raw,stored in rows:
        require(seq == count and count < MAX_REVISIONS, 'saga journal gap or bound')
        snapshot = _decode(raw)
        report, bridge = _review(workflow, policies, snapshot)
        if old is None:
            require(not any(snapshot[k] for k in ('observations','bridges','trusted_receipts','trusted_bridges')), 'invalid genesis snapshot')
        else:
            _advance(old, snapshot)
        head = _head(config, seq, previous, snapshot)
        require(head['head'] == stored, 'saga digest mismatch')
        old,previous = snapshot,stored
        count += 1
    require(count > 0 and head == trusted_head, 'stale or unanchored saga journal')
    return old, report, bridge


def read_saga(path, workflow, policies, trusted_head):
    with closing(_connect(path)) as db, db:
        db.execute('PRAGMA query_only=ON')
        db.execute('BEGIN')
        return _read(db, workflow, policies, trusted_head)


def update_saga(path, workflow, policies, trusted_head, snapshot):
    with closing(_connect(path)) as db, db:
        db.execute('BEGIN IMMEDIATE')
        old, _, _ = _read(db, workflow, policies, trusted_head)
        report, bridge = _review(workflow, policies, snapshot)
        _advance(old, snapshot)
        seq = trusted_head['sequence']+1
        require(seq < MAX_REVISIONS, 'saga revision limit')
        head = _head(_config(workflow, policies), seq, trusted_head['head'], snapshot)
        db.execute('INSERT INTO journal VALUES (?,?,?)', (seq,_encode(snapshot),head['head']))
    return head
