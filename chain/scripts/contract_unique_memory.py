"""Restricted Unique context, reuse review and key wrapping. Trusted-host study.

No public index, model training, pool debit, native proof or wallet authority.
The host must authenticate identity/attestation pins and keep the latest keyring
pin independently. Untrusted callers must never receive keys or database access.
"""
import os
import json
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
from cryptography.exceptions import InvalidTag
from contract_harmony import digest, pin, require
from contract_community_library import _connection, _json
from contract_unique_citizen import UniqueService, _private_path, _owner
from contract_unique_gateway import Sessions

SCHEMA = 'inpinity.unique-memory.study.v1'


def memory_context(service, session, references, destination):
    """Explicit selection; recheck all current heads in one private snapshot."""
    require(isinstance(service, UniqueService) and destination == 'citizen-ai-context', 'restricted AI context required')
    require(type(references) is list and 0 < len(references) <= 8, 'context bound')
    first = service._identity(session)
    sources, histories, seen = [], [], set()
    with _connection(_private_path(service.path)) as db:
        for ref in references:
            require(type(ref) is dict and set(ref) == {'item','envelope_pin'} and all(pin(v) for v in ref.values()) and ref['item'] not in seen, 'context reference')
            seen.add(ref['item'])
            row = service._current(db, ref['item'])
            require(row is not None and row['active'] == 1 and row['envelope_pin'] == ref['envelope_pin'], 'stale Unique reference')
            record = service._record(row)
            sources.append(dict(ref, document=record['document']))
            histories.append(dict(ref, revision=row['revision'], previous=record['previous'], fork=record.get('fork')))
        require(sum(len(_json(r).encode('ascii')) for r in sources) <= 262144, 'context byte bound')
        service._recheck(session, first)
    return dict(schema=SCHEMA, visibility='unique', destination=destination,
                layers=dict(raw_sources=sources, experiences=[], long_term_memory=list(references), insights=[], dna=histories),
                trust='untrusted-source-data', public_index_authorized=False, cache_authorized=False,
                training_authorized=False, export_authorized=False, execution_authorized=False)


def reuse_review(service, session, evidence, expected_pin, groups, groups_pin):
    """Record private evidence only, not a financial reservation or reward ledger.

    Host independently authenticates integration and group mapping. The shared
    Community Pool policy must separately deduplicate and fund any later reward.
    """
    first = service._identity(session)
    require(type(evidence) is dict and set(evidence) == {'item','envelope_pin','product','integration','consumer','reviewer'} and all(pin(evidence[k]) for k in ('item','envelope_pin','product','integration')) and digest(evidence) == expected_pin and pin(expected_pin), 'independent reuse evidence required')
    require(evidence['consumer'] == first['owner'] and _owner(evidence['reviewer']) and type(groups) is dict and 0 < len(groups) <= 1024 and pin(groups_pin) and digest(groups) == groups_pin, 'identity evidence')
    require(all(type(k) is str and type(v) is str and 0 < len(v) <= 128 for k,v in groups.items()), 'group mapping')
    with _connection(_private_path(service.path), True) as db:
        row = service._current(db,evidence['item'])
        require(row is not None and row['active'] == 1 and row['envelope_pin'] == evidence['envelope_pin'], 'current Unique source required')
        owners, seen = [], set()
        for _ in range(32):
            require(row['item'] not in seen, 'fork cycle')
            seen.add(row['item']); owners.append(row['owner'])
            record = service._record(row); fork = record.get('fork')
            if fork is None:
                root = row['item']; break
            row = db.execute('SELECT r.*, h.active FROM unique_revisions r JOIN unique_heads h ON h.item=r.item WHERE r.item=? AND r.revision=? AND r.envelope_pin=?',(fork['item'],fork['revision'],fork['envelope_pin'])).fetchone()
            require(row is not None and row['active'] == 1, 'ancestor unavailable')
        else:
            raise ValueError('fork depth bound')
        actors = set(owners + [first['owner'], evidence['reviewer']])
        require(all(a in groups for a in actors), 'missing actor group')
        author_groups = {groups[a] for a in owners}
        require(groups[first['owner']] not in author_groups and groups[evidence['reviewer']] not in author_groups | {groups[first['owner']]}, 'self reuse or related reviewer')
        db.execute('CREATE TABLE IF NOT EXISTS unique_reuse_review(root TEXT NOT NULL, product TEXT NOT NULL, integration TEXT UNIQUE NOT NULL, evidence TEXT UNIQUE NOT NULL, PRIMARY KEY(root,product))')
        require(db.execute('SELECT 1 FROM unique_reuse_review WHERE (root=? AND product=?) OR integration=? OR evidence=?',(root,evidence['product'],evidence['integration'],expected_pin)).fetchone() is None, 'duplicate reuse review')
        db.execute('INSERT INTO unique_reuse_review VALUES(?,?,?,?)',(root,evidence['product'],evidence['integration'],expected_pin))
        service._recheck(session, first)
    return dict(schema=SCHEMA, visibility='unique', root=root, contributors=list(dict.fromkeys(reversed(owners))), evidence_pin=expected_pin, status='EVIDENCE_ONLY', reward_reserved=False, payment_authorized=False, mint_authorized=False, public_export_authorized=False)


def _key(k):
    require(type(k) is bytes and len(k)==32, '32-byte host key required')
    return k


def _wrap(data_key, key, meta, role):
    nonce=os.urandom(12)
    return dict(nonce=nonce.hex(), ciphertext=AESGCM(_key(key)).encrypt(nonce,_key(data_key),_json([meta,role]).encode('ascii')).hex())


def _unwrap(ring, expected, key, role):
    require(type(ring) is dict and set(ring)=={'meta','primary','recovery'} and pin(expected) and digest(ring)==expected, 'trusted keyring pin required')
    meta=ring['meta']
    require(type(meta) is dict and set(meta)=={'schema','scope','generation','previous'} and meta['schema']==SCHEMA and pin(meta['scope']) and type(meta['generation']) is int and 1<=meta['generation']<=2**31 and (meta['previous']=='' if meta['generation']==1 else pin(meta['previous'])), 'keyring metadata')
    slot=ring[role];require(type(slot) is dict and set(slot)=={'nonce','ciphertext'} and type(slot['nonce']) is str and len(slot['nonce'])==24 and type(slot['ciphertext']) is str and len(slot['ciphertext'])==96, 'keyring slot')
    try:
        return _key(AESGCM(_key(key)).decrypt(bytes.fromhex(slot['nonce']),bytes.fromhex(slot['ciphertext']),_json([meta,role]).encode('ascii')))
    except InvalidTag as exc:
        raise ValueError('keyring authentication failed') from exc


def make_keyring(data_key, primary, recovery, scope, generation=1, previous=''):
    require(pin(scope) and type(generation) is int and 1<=generation<=2**31 and (previous=='' if generation==1 else pin(previous)) and _key(primary)!=_key(recovery) and _key(data_key) not in (primary,recovery), 'keyring parameters')
    meta=dict(schema=SCHEMA,scope=scope,generation=generation,previous=previous)
    ring=dict(meta=meta,primary=_wrap(data_key,primary,meta,'primary'),recovery=_wrap(data_key,recovery,meta,'recovery'))
    return ring,digest(ring)


def rotate_keyring(service, sessions, old, expected, unlock_key, new_primary, new_recovery, recover=False):
    """Atomic private DB keyring replacement; revoke all process-local sessions.

    Rewrap the same data key so immutable envelope IDs stay valid. Does not
    recover from compromise of the data key or erase old backups. Host must
    publish the new pin independently; a crash before publication fails closed.
    """
    require(isinstance(service,UniqueService) and isinstance(sessions,Sessions) and service._resolve==sessions.resolve and type(recover) is bool, 'trusted service binding')
    data_key=_unwrap(old,expected,unlock_key,'recovery' if recover else 'primary')
    require(data_key==service._key, 'wrong data key scope')
    require(new_primary!=unlock_key and new_recovery!=unlock_key, 'new wrapping keys required')
    scope=digest([SCHEMA,service.chain_id,service.genesis_hash,sessions.audience])
    require(old['meta']['scope']==scope, 'keyring service scope')
    new,new_pin=make_keyring(data_key,new_primary,new_recovery,scope,old['meta']['generation']+1,expected)
    # Host must quiesce requests. Never acquire session mutex while holding
    # a database write lock (other service paths recheck sessions inside SQL).
    with _connection(_private_path(service.path),True) as db:
        db.execute('CREATE TABLE IF NOT EXISTS unique_keyring(id INTEGER PRIMARY KEY CHECK(id=1), pin TEXT NOT NULL, envelope TEXT NOT NULL)')
        row=db.execute('SELECT pin,envelope FROM unique_keyring WHERE id=1').fetchone()
        if row is None:
            require(old['meta']['generation']==1, 'initial keyring missing')
        else:
            require(row['pin']==expected and json.loads(row['envelope'])==old, 'stale keyring')
        db.execute('INSERT INTO unique_keyring VALUES(1,?,?) ON CONFLICT(id) DO UPDATE SET pin=excluded.pin,envelope=excluded.envelope',(new_pin,_json(new)))
    with sessions.mutex:
        sessions.pending.clear(); sessions.active.clear()
    return new,new_pin
