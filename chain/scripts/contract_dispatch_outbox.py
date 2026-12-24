"""Bounded shared proposal/outbox study; no signer, executor or bridge.
All host pins and the latest external witness head must be independently trusted.
One SQLite authority per configured deployment; not global across separate DBs.
External checkpoint publication is not atomic with the local commit.
"""
import re
from contextlib import closing
from pathlib import Path
from contract_harmony import digest, require, pin, name
from contract_product_guardian import _amount
from contract_transaction_bridge import (_scope, _base58, review_transaction,
                                         checkpoint_body, verify_checkpoint, CHECKPOINT)
from contract_recovery_witness import _members
from contract_saga_store import _connect, _encode, _decode

SCHEMA = 'inpinity.dispatch-outbox.study.v1'
MAX_ROWS = 1024


def _pinned(value, expected):
    require(pin(expected) and digest(value) == expected, 'host pin mismatch')


def _target(network, target):
    family = _scope(network)
    if family == 'evm':
        require(type(target) is str and re.fullmatch(r'0x[0-9a-f]{40}', target) and target != '0x'+'0'*40, 'target address')
    elif family == 'cosmos':
        require(name(target), 'target module')
    else:
        _base58(target, 32)


def _typed(row):
    require(type(row) is dict and set(row) == {'type','unit','decimals','asset','value'}, 'typed output')
    t, v = row['type'], row['value']
    # First slice deliberately supports only raw scalar data, not bridged assets.
    require(row['unit'] == 'raw' and type(row['decimals']) is int and row['decimals'] == 0 and row['asset'] == '', 'asset adapter required')
    require((t == 'uint256' and type(v) is int and 0 <= v < 2**256) or
            (t == 'int256' and type(v) is int and -2**255 <= v < 2**255) or
            (t == 'bool' and type(v) is bool) or
            (t == 'bytes32' and type(v) is str and re.fullmatch('[0-9a-f]{64}',v)), 'scalar type or range')


def build_draft(source, source_pin, receipt, receipt_pin, output, template, template_pin,
                policy, policy_pin, boundary, boundary_pin):
    """The receipt effect pin must commit to the entire typed output fixture.
    Cross-chain proof pin is a host attestation reference, not a proof check.
    No tx hash is guessed before signing; this is only an unsigned call draft.
    """
    reviewed = review_transaction(source, source_pin, receipt, receipt_pin)
    require(reviewed['status'] == 'success', 'source not successful')
    _typed(output)
    require(digest(output) == receipt['effect_pin'], 'output not bound to source effect')
    _pinned(template, template_pin); _pinned(policy, policy_pin)
    fields = {'product','network','target','target_fingerprint','function','input_type','fee_asset','fee_limit'}
    require(type(template) is dict and set(template) == fields, 'template fields')
    require(template['product'] == source['product'] and all(pin(template[k]) for k in ('product','target_fingerprint','function','fee_asset')) and _amount(template['fee_limit']), 'template scope')
    _target(template['network'], template['target'])
    require(template['input_type'] == output['type'], 'input type mismatch')
    require(type(policy) is dict and set(policy) == {'product','network','target','target_fingerprint','functions','fee_asset','fee_cap','enabled'}, 'draft policy fields')
    require(all(template[k] == policy[k] for k in ('product','network','target','target_fingerprint','fee_asset')) and policy['enabled'] is True, 'draft policy scope')
    f = policy['functions']
    require(type(f) is list and 0 < len(f) <= 64 and all(pin(x) for x in f) and len(set(f)) == len(f) and template['function'] in f, 'function not declared')
    require(_amount(policy['fee_cap']) and template['fee_limit'] <= policy['fee_cap'], 'draft fee limit')
    if source['network'] != template['network']:
        _pinned(boundary, boundary_pin)
        require(type(boundary) is dict and set(boundary) == {'source_receipt','target_template','proof_pin'} and boundary['source_receipt'] == receipt_pin and boundary['target_template'] == template_pin and pin(boundary['proof_pin']), 'boundary mismatch')
    else:
        require(boundary is None and boundary_pin == '', 'unexpected boundary')
    call = digest([SCHEMA,'call',template['function'],output])
    # Conservative single use per source transaction and destination endpoint.
    # Exclude mutable product/workflow/version/fee/input labels from replay key.
    key = digest([SCHEMA,'replay',source['network'],source['tx'],template['network'],template['target']])
    return {'replay_key':key,'source_pin':source_pin,'receipt_pin':receipt_pin,
            'template_pin':template_pin,'policy_pin':policy_pin,'boundary_pin':boundary_pin,
            'call_pin':call,'template':template,'output':output,
            'execution_authorized':False,'proof_verified':False}


def _config(scope, members, threshold):
    _members(members, threshold); require(pin(scope), 'dispatch scope')
    return digest([SCHEMA,scope,members,threshold])


def create_dispatch(path, scope, members, threshold):
    config = _config(scope,members,threshold)
    with Path(path).open('xb'): pass
    with closing(_connect(path)) as db, db:
        db.execute('BEGIN IMMEDIATE')
        db.execute('CREATE TABLE config(pin TEXT NOT NULL)')
        db.execute('INSERT INTO config VALUES (?)',(config,))
        db.execute('CREATE TABLE outbox(seq INTEGER PRIMARY KEY,replay TEXT UNIQUE NOT NULL,draft TEXT NOT NULL,body TEXT NOT NULL,signatures TEXT)')


def _read(db,scope,members,threshold,verify):
    config = _config(scope,members,threshold)
    require(db.execute('SELECT pin FROM config LIMIT 2').fetchall()==[(config,)], 'dispatch config mismatch')
    prior, pending, ledger, count = None, None, config, 0
    seen = set()
    for seq,key,raw,bodyraw,sigraw in db.execute('SELECT seq,replay,draft,body,signatures FROM outbox ORDER BY seq LIMIT ?', (MAX_ROWS+1,)):
        count += 1
        require(seq==count and count<=MAX_ROWS and pending is None, 'outbox gap, bound or pending predecessor')
        draft,body = _decode(raw),_decode(bodyraw)
        require(type(draft) is dict and pin(key) and key not in seen and draft.get('replay_key')==key and draft.get('execution_authorized') is False, 'invalid stored draft')
        seen.add(key)
        ledger = digest([SCHEMA,'ledger',ledger,seq,draft])
        require(body==checkpoint_body(scope,seq,'' if prior is None else prior['head'],ledger),'outbox checkpoint mismatch')
        if sigraw is None:
            pending = body
        else:
            prior = verify_checkpoint(body,_decode(sigraw),members,threshold,prior,ledger,verify)
    return prior,pending,ledger,count


def reserve_draft(path,scope,members,threshold,external_head,verify,**inputs):
    draft = build_draft(**inputs)
    with closing(_connect(path)) as db, db:
        db.execute('BEGIN IMMEDIATE')
        prior,pending,ledger,count = _read(db,scope,members,threshold,verify)
        require(prior==external_head and pending is None, 'checkpoint publication pending or stale external head')
        require(count<MAX_ROWS,'dispatch bound')
        require(db.execute('SELECT 1 FROM outbox WHERE replay=?',(draft['replay_key'],)).fetchone() is None,'global replay reservation exists')
        body = checkpoint_body(scope,count+1,'' if prior is None else prior['head'],digest([SCHEMA,'ledger',ledger,count+1,draft]))
        db.execute('INSERT INTO outbox VALUES (?,?,?,?,NULL)',(count+1,draft['replay_key'],_encode(draft),_encode(body)))
    return {'draft':draft,'checkpoint':body,'execution_authorized':False}


def publication_pending(path,scope,members,threshold,external_head,verify):
    """Recover a pending publication; external head may already be its signed head.
    In that case caller must recover the quorum certificate and acknowledge it.
    """
    with closing(_connect(path)) as db, db:
        db.execute('BEGIN')
        prior,pending,_,_ = _read(db,scope,members,threshold,verify)
        expected = None if pending is None else {'product':scope,'sequence':pending['sequence'],
                     'head':digest([CHECKPOINT,pending,members,threshold])}
        require(external_head==prior or (pending is not None and external_head==expected),'external head conflict or rollback')
        draft = None if pending is None else _decode(db.execute('SELECT draft FROM outbox WHERE seq=?',(pending['sequence'],)).fetchone()[0])
        return {'pending':pending,'draft':draft,'external_matches_pending':pending is not None and external_head==expected,'execution_authorized':False}


def acknowledge_publication(path,scope,members,threshold,external_head,signatures,verify):
    """Acknowledge ONLY an independently published head with a valid certificate."""
    with closing(_connect(path)) as db, db:
        db.execute('BEGIN IMMEDIATE')
        prior,pending,ledger,_ = _read(db,scope,members,threshold,verify)
        require(pending is not None,'no pending publication')
        signed = verify_checkpoint(pending,signatures,members,threshold,prior,ledger,verify)
        require(signed==external_head,'publication not independently acknowledged')
        db.execute('UPDATE outbox SET signatures=? WHERE seq=? AND signatures IS NULL',(_encode(signatures),pending['sequence']))
    return signed


def reserve_saga_continuation(path,scope,members,threshold,external_head,verify,
                              saga_path,workflow,policies,saga_head,**inputs):
    """Draft a continuation of a fully matched persisted saga, not rewrite it.
    Caller supplies independently pinned output/template/policy/boundary; the
    source plan and receipt are reconstructed from the existing saga journal.
    This does not install a cross-store transaction or authorize execution.
    """
    from contract_saga_store import read_saga
    require(not set(inputs) & {'source','source_pin','receipt','receipt_pin'}, 'source comes from saga')
    snapshot,report,_ = read_saga(saga_path,workflow,policies,saga_head)
    require(report['results'] and all(row['status']=='RECEIPT_MATCH' for row in report['results']), 'saga not fully matched')
    last=workflow['steps'][-1]
    source=last['plan']; observation=snapshot['observations'][last['id']]
    return reserve_draft(path,scope,members,threshold,external_head,verify,
                         source=source,source_pin=digest(source),receipt=observation['receipt'],
                         receipt_pin=snapshot['trusted_receipts'][last['id']],**inputs)
