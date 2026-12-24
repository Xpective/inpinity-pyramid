"""Offline event evidence adapter. Does not verify consensus or grant authority."""
import hashlib
import json
import re

LIMIT = 4096
EVM_SCHEMA = 'inpinity.contract-event-observation.v1'
HEX = re.compile(r'[0-9a-f]{64}\Z')


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(',', ':'),
                                     ensure_ascii=True, allow_nan=False).encode('ascii')).hexdigest()


def hash_ok(value):
    return type(value) is str and HEX.fullmatch(value) is not None


def evm_identity(event):
    """Preserve the existing contract_event_reader ID and content digest."""
    require(type(event) is dict and event.get('schema') == EVM_SCHEMA, 'invalid event schema')
    chain, genesis, tx, ordinal = (event.get(k) for k in ('chain_id', 'genesis_hash', 'transaction_hash', 'receipt_log_index'))
    require(type(chain) is str and 0 < len(chain) <= 78 and re.fullmatch('[1-9][0-9]*', chain) and int(chain) < 2**256, 'invalid chain')
    require(all(type(v) is str and v.startswith('0x') and hash_ok(v[2:]) for v in (genesis, tx, event.get('block_hash'))), 'invalid hash')
    require(type(ordinal) is int and 0 <= ordinal < LIMIT, 'invalid ordinal')
    address = event.get('address')
    require(type(address) is str and re.fullmatch(r'0x[0-9a-f]{40}', address), 'invalid emitter')
    eid = digest([EVM_SCHEMA, chain, genesis, tx, ordinal])
    require(event.get('event_id') == eid, 'event identity mismatch')
    content = digest({k: v for k, v in event.items() if k != 'content_sha256'})
    require(event.get('content_sha256') == content, 'event content mismatch')
    return eid, content


def classify(event, trusted=None):
    """Trusted evidence must come from an independent host verifier, NEVER RPC input.

    This checks equality with that verifier's evidence, not proof validity.
    No result authorizes settlement. Reorg observations are not silently replaced.
    """
    eid, content = evm_identity(event)
    status = 'observed'
    if trusted is not None:
        require(type(trusted) is dict and set(trusted) == {'event_id', 'content_sha256', 'block_hash', 'verdict'}, 'invalid evidence')
        require(trusted['event_id'] == eid and trusted['content_sha256'] == content and trusted['block_hash'] == event['block_hash'], 'evidence mismatch')
        require(trusted['verdict'] in ('included', 'finalized', 'orphaned'), 'unknown verdict')
        status = trusted['verdict']
    return {'event_id': eid, 'content_sha256': content, 'status': status,
            'source': 'detached-observation' if trusted is None else 'host-evidence-relative',
            'settlement_authorized': False}


def interaction_graph(events, edges, evidence):
    """Only host-evidence-relative finalized nodes and explicitly attested edges.

    Same transaction/emitter is NOT proof of a call or causal relation.
    Evidence is a host-supplied mapping of event IDs and an edge attestation set.
    """
    require(type(events) is list and type(edges) is list and len(events) <= LIMIT and len(edges) <= LIMIT, 'graph budget')
    require(type(evidence) is dict and set(evidence) == {'events', 'edge_pins'} and type(evidence['events']) is dict and type(evidence['edge_pins']) is set, 'invalid graph evidence')
    require(len(evidence['events']) <= LIMIT and len(evidence['edge_pins']) <= LIMIT, 'evidence budget')
    nodes = {}
    for event in events:
        eid, _ = evm_identity(event)
        require(eid not in nodes, 'duplicate event')
        verdict = classify(event, evidence['events'].get(eid))
        require(verdict['status'] == 'finalized', 'event not finalized relative to evidence')
        nodes[eid] = {'id': eid, 'chain': event['chain_id'], 'genesis': event['genesis_hash'], 'address': event['address'], 'content_sha256': verdict['content_sha256']}
    accepted = {}
    for edge in edges:
        require(type(edge) is dict and set(edge) == {'source', 'target', 'kind'}, 'invalid edge')
        a, b, kind = edge['source'], edge['target'], edge['kind']
        require(hash_ok(a) and hash_ok(b) and a != b and a in nodes and b in nodes, 'unknown edge endpoint')
        require(kind in ('call-trace', 'message-link'), 'unknown relation')
        # Cross-chain message linkage is not supported by this EVM-only candidate.
        require((nodes[a]['chain'], nodes[a]['genesis']) == (nodes[b]['chain'], nodes[b]['genesis']), 'cross-chain edge unsupported')
        pin = digest(['inpinity.interaction-edge.v1', edge, nodes[a]['content_sha256'], nodes[b]['content_sha256']])
        require(pin in evidence['edge_pins'] and pin not in accepted, 'unattested or duplicate edge')
        accepted[pin] = dict(edge, evidence_pin=pin)
    return {'nodes': [nodes[k] for k in sorted(nodes)], 'edges': [accepted[k] for k in sorted(accepted)],
            'source': 'host-evidence-relative', 'settlement_authorized': False}
