"""Prepare an opaque candidate commitment from a verified encrypted Genome.

The opening stays private, including the nonce and original detached pins.
No transaction signing, RPC, automatic capture, or publication.
"""
import json
from pathlib import Path
import re
import secrets

from knowledge import active_snapshot as local, continuity as c, encrypted_genome as encrypted

SCHEMA="inpinity.private-genome.opening.v1"
GENESIS="ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
REQUEST="inpinity.private-genome.request.candidate.v1"


def require(ok,message):
    if not ok:
        raise ValueError(message)


def commitment(fields):
    require(isinstance(fields,list) and len(fields)==10 and all(isinstance(s,str) for s in fields)
            and fields[0]==SCHEMA and re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,95}",fields[1])
            and c.hash_ok(fields[2]) and re.fullmatch(r"[a-z0-9]{1,255}",fields[3])
            and (fields[5]=="" or c.hash_ok(fields[5])) and all(c.hash_ok(s) for s in fields[6:]),
            "private genome opening profile")
    require(c.height(fields[4])<=2**63-1,"window bound")
    return c.pin(SCHEMA,fields)


def prepare(*,archive,ciphertext,capture,manifest,identity,network,authority,window,previous):
    # Validate selection before expensive decryption. Keep original
    # pins and randomness outside the public candidate request.
    fields=[SCHEMA,network,GENESIS,authority,window,previous,ciphertext,capture,manifest,secrets.token_hex(32)]
    opaque=commitment(fields)
    report=encrypted.open_vault(archive,ciphertext,capture,manifest,identity)
    require(report["age_authenticated"] is True and report["component_replay_verified"] is True,
            "encrypted recovery verification required")
    return {"schema":SCHEMA,"fields":fields,"commitment_sha256":opaque}


def public_request(opening,expected):
    require(isinstance(opening,dict) and set(opening)=={"schema","fields","commitment_sha256"} and
            opening["schema"]==SCHEMA and c.hash_ok(expected),"opening envelope")
    fields=opening["fields"]
    require(commitment(fields)==opening["commitment_sha256"]==expected and fields[2]==GENESIS,
            "opening commitment or genesis mismatch")
    # Explicit public allowlist. No nonce, private manifest, capture or
    # ciphertext pin, archive filename, size, source labels or key.
    return {"schema":REQUEST,"chain_id":fields[1],"genesis_root":fields[2],"authority":fields[3],
            "window_end":fields[4],"expected_previous_record_sha256":fields[5],
            "commitment_sha256":expected,"transaction_prepared":False,"stored_on_chain":False}


def verify(opening,expected,archive,identity):
    request=public_request(opening,expected)
    fields=opening["fields"]
    report=encrypted.open_vault(archive,fields[6],fields[7],fields[8],identity)
    require(report["age_authenticated"] is True and report["component_replay_verified"] is True,
            "encrypted recovery verification required")
    return dict(request,private_opening_verified=True,archive_replay_verified=True,
                historical_learning_existence_verified=False,chain_admission_verified=False)


def read_opening(path):
    path=Path(path)
    require(path.is_file() and not path.is_symlink() and path.stat().st_mode&0o077==0,
            "private opening file required (chmod 600)")
    with path.open("rb") as stream:
        raw=stream.read(8193)
    require(0<len(raw)<=8192,"opening size")
    body=json.loads(raw,object_pairs_hook=local.unique)
    require(c.canonical(body)==raw,"opening encoding")
    return body
