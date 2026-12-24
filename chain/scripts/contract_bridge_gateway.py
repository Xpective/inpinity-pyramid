"""Read-only binding of cross-network evidence to a planned transition.
The host MUST supply pins obtained from independent protocol verification.
This is not a bridge, IBC light client, proof verifier or authorization.
"""
from contract_harmony import digest, require, pin, name
from contract_transaction_bridge import _scope, review_transaction

SCHEMA = 'inpinity.bridge-binding.study.v1'
PROTOCOLS = {'ibc', 'external-attestation', 'verified-message'}


def bridge_binding(product, source, target, source_observation, protocol, proof_pin):
    require(pin(product) and type(source) is dict and type(target) is dict, 'bridge scope')
    a, b = source['plan'], target['plan']
    require(a['product'] == b['product'] == product and a['network'] != b['network'], 'bridge networks')
    require(name(source['id']) and name(target['id']) and source['id'] != target['id'], 'bridge steps')
    require(type(protocol) is str and protocol in PROTOCOLS and pin(proof_pin), 'bridge protocol reference')
    af, bf = _scope(a['network']), _scope(b['network'])
    require(protocol != 'ibc' or af == bf == 'cosmos', 'unsupported IBC profile')
    require(source_observation['state'] == 'resolved', 'unresolved bridge source')
    reviewed = review_transaction(a, digest(a), source_observation['receipt'], source_observation['receipt_pin'])
    require(reviewed['status'] == 'success', 'failed bridge source')
    return {'schema': SCHEMA, 'product': product, 'source_step': source['id'],
            'target_step': target['id'], 'source_plan_pin': digest(a), 'target_plan_pin': digest(b),
            'source_receipt_pin': reviewed['receipt_pin'], 'protocol': protocol, 'proof_pin': proof_pin}


def review_bridge_inputs(workflow, observations, bridge_rows, trusted_receipts, trusted_bridges):
    """Independent host pins must cover exactly the observed evidence.
    No inclusion/finality/bridge validity follows from hashing these fields.
    """
    for value in (observations, bridge_rows, trusted_receipts, trusted_bridges):
        require(type(value) is dict and len(value) <= 64, 'bridge input bound')
    require(all(pin(v) for v in trusted_receipts.values()) and all(pin(v) for v in trusted_bridges.values()), 'trusted evidence pins')
    resolved = {k for k, v in observations.items() if type(v) is dict and v.get('state') == 'resolved'}
    require(set(trusted_receipts) == resolved, 'receipt evidence coverage')
    for k in resolved:
        require(observations[k]['receipt_pin'] == trusted_receipts[k] == digest(observations[k]['receipt']), 'external receipt mismatch')
    required = set()
    steps = workflow['steps']
    for source, target in zip(steps, steps[1:]):
        sid = target['id']
        if sid not in observations or source['plan']['network'] == target['plan']['network']:
            continue
        required.add(sid)
        require(sid in bridge_rows and sid in trusted_bridges and source['id'] in resolved, 'missing bridge evidence')
        row = bridge_rows[sid]
        require(type(row) is dict and row.get('schema') == SCHEMA, 'bridge evidence fields')
        expected = bridge_binding(workflow['product'], source, target, observations[source['id']], row.get('protocol'), row.get('proof_pin'))
        require(row == expected and digest(row) == trusted_bridges[sid] == target['bridge_pin'] == observations[sid]['bridge_pin'], 'bridge evidence mismatch')
    require(set(bridge_rows) == set(trusted_bridges) == required, 'unexpected bridge evidence')
    return {'matched_boundaries': len(required), 'proof_verified': False, 'settlement_authorized': False}
