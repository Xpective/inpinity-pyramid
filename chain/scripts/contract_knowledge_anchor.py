"""Prepare native public bundle anchor inputs from the existing catalogue.
No state write, transaction broadcast or registration. Unique/private content
is deliberately excluded; even its metadata is not published by this adapter.
"""
from contract_community_library import _connection, _json
from contract_community_intelligence import _revision
from contract_code_merkle import _manifest, _body, _rows
from contract_harmony import digest, pin, require

SCHEMA='inpinity.public-bundle-anchor.candidate.v1'


def prepare(database, publication, manifest, expected):
    require(pin(publication) and pin(expected), 'public anchor identity')
    body,files=_manifest(manifest,expected)
    with _connection(database) as c:
        row,doc=_revision(c,publication,True)
        require(doc['visibility']=='public' and body['publication']==publication and _body(publication,doc)==body and _rows(doc)==files, 'public catalogue and source root mismatch')
        candidate=dict(schema=SCHEMA,publication=publication,manifest_pin=expected,root=body['root'],count=body['count'],listing=row['listing'],revision=row['revision'],publisher=row['publisher'],previous=row['previous'],fork=row['fork'])
    return dict(candidate=candidate,candidate_pin=digest(candidate),manifest_json=_json(body),stored_on_chain=False,registration_authorized=False,chain_anchor_verified=False)
