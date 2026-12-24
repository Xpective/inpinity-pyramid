"""Offline typed links for the existing project manifest; never signs or executes.
Profiles and event evidence must be independently pinned by a trusted host.
Matching declarations are not proof of ABI, code, permissions or finality.
"""
import re
from event_finality_gateway import classify, digest, hash_ok, require

SCHEMA = 'inpinity.contract-harmony.study.v1'
MAX = 1024


def name(v):
    return type(v) is str and re.fullmatch(r'[a-zA-Z][a-zA-Z0-9_.-]{0,95}', v) is not None


def pin(v):
    return hash_ok(v) and v != '0'*64


def fingerprint(component, profile, components):
    """Bind declared deployment/version/artifact/interface to detached observations.
    SHA256 fields refer to declared artifact bytes, not EVM EXTCODEHASH.
    """
    require(type(profile) is dict and set(profile) == {'artifact_pin','interface_pin','code_sha256','abi_sha256','inputs','outputs'}, 'profile fields')
    require(profile['artifact_pin'] == component['artifact'] and profile['interface_pin'] == component['interface'], 'stale manifest interface')
    require(all(pin(profile[k]) for k in ('artifact_pin','interface_pin','code_sha256','abi_sha256')), 'invalid fingerprint')
    assets = {}
    for side in ('inputs','outputs'):
        ports = profile[side]
        require(type(ports) is dict and len(ports) <= 64, 'port limit')
        for key, desc in ports.items():
            require(name(key) and type(desc) is dict and set(desc) == {'type','unit','decimals','asset'}, 'port fields')
            require(desc['type'] in ('uint256','int256','bool','address','bytes32') and name(desc['unit']), 'unsupported port type')
            require(type(desc['decimals']) is int and 0 <= desc['decimals'] <= 255, 'decimals')
            require(type(desc['asset']) is str and len(desc['asset']) <= 256, 'asset identity')
            if desc['type'] not in ('uint256','int256'):
                require(desc['decimals'] == 0 and desc['asset'] == '' and desc['unit'] == 'raw', 'nonnumeric port')
            if desc['unit'] == 'token':
                asset = desc['asset']
                require(asset in components and components[asset]['kind'] in ('token','native') and components[asset]['network'] == component['network'], 'unknown or foreign token asset')
                assets[asset] = components[asset]
            elif desc['unit'] == 'nft-id':
                asset = desc['asset']
                require(desc['type'] == 'uint256' and desc['decimals'] == 0 and asset in components
                        and components[asset]['kind'] == 'nft' and components[asset]['network'] == component['network'],
                        'unknown or foreign NFT collection')
                assets[asset] = components[asset]
            else:
                require(desc['asset'] == '', 'unexpected asset')
    return digest([SCHEMA, component, profile, assets])


def review_links(components, dependencies, profiles, profiles_pin, links):
    """Use components/dependencies returned by project_multichain._parse.
    Links are dataflow declarations, not calls. No implicit conversions.
    """
    require(type(profiles) is dict and 0 < len(profiles) <= MAX and pin(profiles_pin) and digest(profiles) == profiles_pin, 'profile pin or limit')
    require(type(links) is list and len(links) <= MAX, 'link limit')
    fps = {}
    for cid, profile in profiles.items():
        require(cid in components, 'unknown profile component')
        fps[cid] = fingerprint(components[cid], profile, components)
    accepted, targets = [], set()
    for row in links:
        require(type(row) is dict and set(row) == {'source','output','target','input','source_fingerprint','target_fingerprint'}, 'link fields')
        a,b = row['source'],row['target']
        require(type(a) is str and type(b) is str and a != b and a in fps and b in fps, 'link component')
        require(row['source_fingerprint'] == fps[a] and row['target_fingerprint'] == fps[b], 'stale link fingerprint')
        require(components[a]['network'] == components[b]['network'], 'cross-network adapter required')
        require((b,a) in dependencies and dependencies[b,a]['kind'] == 'local', 'undeclared dependency')
        out, inp = row['output'],row['input']
        require(name(out) and name(inp) and out in profiles[a]['outputs'] and inp in profiles[b]['inputs'], 'unknown port')
        require(profiles[a]['outputs'][out] == profiles[b]['inputs'][inp], 'type, unit, decimals or asset mismatch')
        require((b,inp) not in targets, 'ambiguous input binding')
        targets.add((b,inp))
        accepted.append(dict(row, link_pin=digest([SCHEMA,row])))
    body = {'schema':SCHEMA,'profiles_pin':profiles_pin,'links':sorted(accepted,key=lambda r:r['link_pin']),
            'fingerprints':fps,'declarations_match':True,'live_code_verified':False,
            'execution_authorized':False,'settlement_authorized':False}
    return {'body':body,'report_sha256':digest(body)}


def propose_link(components, dependencies, profiles, profiles_pin, source, output, target, input_port):
    """Four user selections; derive version pins, then validate the candidate.
    Caller still has to review/approve it; no implicit permission or execution.
    """
    require(source in components and target in components and source in profiles and target in profiles, 'unknown component')
    row = dict(source=source, output=output, target=target, input=input_port,
               source_fingerprint=fingerprint(components[source], profiles[source], components),
               target_fingerprint=fingerprint(components[target], profiles[target], components))
    review_links(components, dependencies, profiles, profiles_pin, [row])
    return row


def review_project_links(manifest, manifest_pin, profiles, profiles_pin, links):
    from project_multichain import _parse
    _, components, dependencies = _parse(manifest, manifest_pin)
    report = review_links(components, dependencies, profiles, profiles_pin, links)
    report['body']['manifest_pin'] = manifest_pin
    report['report_sha256'] = digest(report['body'])
    return report


def replay_window(events, evidence, window_pin, prior_head):
    """Rebuild an ordered EVM window relative to independently supplied evidence.
    Digest only, not a persistent cursor: order and uniqueness are window-local.
    A caller must separately authenticate windows, network and cursor continuity.
    """
    require(type(events) is list and len(events) <= MAX and type(evidence) is dict and len(evidence) <= MAX, 'window limit')
    require(pin(window_pin) and digest(events) == window_pin and pin(prior_head), 'window or predecessor pin')
    ids, last, network, head = set(), None, None, prior_head
    for e in events:
        require(type(e) is dict and pin(e.get('event_id')), 'invalid event')
        verdict = classify(e, evidence.get(e['event_id']))
        require(verdict['status'] == 'finalized', 'not finalized relative to host evidence')
        eid = verdict['event_id']
        require(eid not in ids, 'duplicate event')
        ids.add(eid)
        height, tx, ordinal = e.get('height'), e.get('transaction_index'), e.get('receipt_log_index')
        require(type(height) is str and re.fullmatch(r'0|[1-9][0-9]{0,19}',height) and int(height) < 2**64, 'event height')
        require(type(tx) is int and 0 <= tx < 2**32, 'transaction position')
        order = (int(height),tx,ordinal)
        scope = (e['chain_id'],e['genesis_hash'])
        require(network is None or network == scope, 'mixed replay network')
        require(last is None or order > last, 'unordered replay')
        network,last = scope,order
        head = digest([SCHEMA,'replay',head,eid,verdict['content_sha256']])
    return {'head':head,'count':len(events),'window_pin':window_pin,'prior_head':prior_head,
            'source':'host-evidence-relative','finality_proven':False,'completeness_proven':False,'settlement_authorized':False}
