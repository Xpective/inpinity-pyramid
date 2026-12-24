"""Local durable witness anti-equivocation study. No distributed service.
Reserve before releasing signature. Trusted storage and latest head are required;
restoring a stale witness DB can defeat local anti-equivocation. Rotation review
is detached and cannot alter the installed witness configuration.
"""
import sqlite3
from pathlib import Path
from contextlib import closing
from contract_harmony import digest, require, pin, name
from contract_transaction_bridge import CHECKPOINT, checkpoint_body

ROTATION='inpinity.witness-rotation.study.v1'


def _members(members, threshold):
    require(type(members) is dict and 3<=len(members)<=64 and all(name(k) and pin(v) for k,v in members.items()) and len(set(members.values()))==len(members),'member keys')
    require(type(threshold) is int and 2*len(members)//3+1<=threshold<=len(members),'unsafe quorum')


def _config(product, member, members, threshold):
    _members(members,threshold); require(pin(product) and member in members,'witness identity')
    return digest([CHECKPOINT,product,member,members,threshold])


def create_witness(path, product, member, members, threshold):
    config=_config(product,member,members,threshold)
    # Exclusive creation; never silently replace a lost database.
    with Path(path).open('xb'): pass
    with closing(sqlite3.connect(path)) as db, db:
        db.execute('CREATE TABLE config(pin TEXT NOT NULL)'); db.execute('INSERT INTO config VALUES (?)',(config,))
        db.execute('CREATE TABLE votes(seq TEXT PRIMARY KEY, head TEXT NOT NULL)')


def witness_vote(path, body, member, members, threshold, prior, expected_ledger_pin, sign, verify_signature):
    require(type(body) is dict and set(body)=={'schema','product','sequence','previous','ledger_pin'},'checkpoint fields')
    require(body==checkpoint_body(body['product'],body['sequence'],body['previous'],body['ledger_pin']) and body['ledger_pin']==expected_ledger_pin,'checkpoint body')
    config=_config(body['product'],member,members,threshold)
    seq=body['sequence']; head=digest([CHECKPOINT,body,members,threshold])
    if prior is None: require(seq==1,'missing trusted prior')
    else: require(type(prior) is dict and set(prior)=={'product','sequence','head'} and prior['product']==body['product'] and type(prior['sequence']) is int and prior['sequence']==seq-1 and pin(prior['head']) and prior['head']==body['previous'],'trusted predecessor mismatch')
    with closing(sqlite3.connect(Path(path).resolve().as_uri()+'?mode=rw',uri=True,timeout=10)) as db, db:
        db.execute('BEGIN IMMEDIATE')
        require(db.execute('SELECT pin FROM config').fetchall()==[(config,)],'witness configuration mismatch')
        # Decimal fixed-width keys preserve order beyond SQLite signed integers.
        last=db.execute('SELECT seq,head FROM votes ORDER BY seq DESC LIMIT 1').fetchone()
        key=f'{seq:020d}'
        if last is not None and last[0]==key: require(last[1]==head,'equivocation refused')
        else:
            require((last is None and seq==1) or (last is not None and int(last[0])==seq-1 and prior is not None and last[1]==prior['head']),'witness history gap or stale head')
            db.execute('INSERT INTO votes VALUES (?,?)',(key,head))
    # If signer fails, vote reservation survives. Retrying same head is safe.
    message=bytes.fromhex(head); sig=sign(message)
    require(type(sig) is bytes and len(sig)==64 and verify_signature(bytes.fromhex(members[member]),message,sig) is True,'invalid witness signature')
    return sig.hex()


def review_rotation(product, head, old_members, old_threshold, new_members, new_threshold, old_signatures, new_signatures, verify_signature):
    """Dual quorum attestation of proposed rotation; no install or key management."""
    _members(old_members,old_threshold);_members(new_members,new_threshold)
    require(pin(product) and type(head) is dict and set(head)=={'product','sequence','head'} and head['product']==product and type(head['sequence']) is int and 1<=head['sequence']<2**64 and pin(head['head']),'rotation anchor')
    require(old_members!=new_members or old_threshold!=new_threshold,'unchanged membership')
    import re
    proposal=digest([ROTATION,product,head,old_members,old_threshold,new_members,new_threshold])
    for role,keys,threshold,sigs in [('old',old_members,old_threshold,old_signatures),('new',new_members,new_threshold,new_signatures)]:
        require(type(sigs) is dict and threshold<=len(sigs)<=len(keys),'rotation quorum')
        message=bytes.fromhex(digest([ROTATION,role,proposal]))
        for member,sig in sigs.items():
            require(member in keys and type(sig) is str and re.fullmatch('[0-9a-f]{128}',sig) is not None and verify_signature(bytes.fromhex(keys[member]),message,bytes.fromhex(sig)) is True,'rotation signature')
    return {'proposal_pin':proposal,'dual_quorum_verified':True,'activation_authorized':False}
