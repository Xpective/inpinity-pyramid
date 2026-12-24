"""Offline connection suggestions and reusable blueprints for Contract Harmony.

All descriptors are declarations, not discovered on-chain interfaces. No RPC,
ABI/IDL parser, automatic conversion, contract call, signer, or settlement.
"""
from contract_harmony import review_links, digest, require

SCHEMA = 'inpinity.contract-product-studio.study.v1'
MAX_COMPARISONS = 65536
MAX_SUGGESTIONS = 1024
# Adapter catalog only. Method names are illustrative interface conventions,
# not evidence a particular deployment implements them or grants permission.
ADAPTERS = {
    'erc20': ('evm', ('token',), ('balanceOf', 'decimals', 'allowance', 'transfer', 'transferFrom')),
    'erc721': ('evm', ('nft',), ('ownerOf', 'balanceOf', 'safeTransferFrom')),
    'erc1155': ('evm', ('contract', 'nft'), ('balanceOf', 'balanceOfBatch', 'safeTransferFrom')),
    'spl-token': ('solana', ('token',), ('account-balance', 'mint-decimals', 'transferChecked')),
    'native-bank': ('cosmos', ('native',), ('balance', 'supply', 'send')),
    'native-module': ('cosmos', ('module',), ('query',)),
}
# Templates bind named roles and ports, never create a dependency or choose
# permissions implicitly. They reuse Harmony's exact declared port matching.
TEMPLATES = {
    'game-crafting': {
        'roles': {'resources': ('contract', 'nft'), 'forge': ('contract',), 'items': ('nft',)},
        'links': [('resources', 'available', 'forge', 'resources'), ('forge', 'item_id', 'items', 'item_id')],
        'asset_rules': [('forge', 'item_id', 'nft-id', 'items')],
    },
    'nft-marketplace': {
        'roles': {'nft': ('nft',), 'market': ('contract',), 'payment': ('token', 'native')},
        'links': [('nft', 'item_id', 'market', 'item_id'), ('payment', 'amount', 'market', 'price')],
        'asset_rules': [('nft', 'item_id', 'nft-id', 'nft'), ('payment', 'amount', 'token', 'payment')],
    },
    'staking': {
        'roles': {'asset': ('token', 'native'), 'vault': ('contract', 'module')},
        'links': [('asset', 'amount', 'vault', 'deposit_amount')],
        'asset_rules': [('asset', 'amount', 'token', 'asset')],
    },
    'dex-quote': {
        'roles': {'asset_in': ('token', 'native'), 'asset_out': ('token', 'native'), 'pool': ('contract', 'module')},
        'links': [('asset_in', 'amount', 'pool', 'amount_in'), ('asset_out', 'amount', 'pool', 'minimum_out')],
        'asset_rules': [('asset_in', 'amount', 'token', 'asset_in'), ('asset_out', 'amount', 'token', 'asset_out')],
    },
    'dao-governance': {
        'roles': {'voting_asset': ('token', 'native'), 'governor': ('contract', 'module')},
        'links': [('voting_asset', 'voting_power', 'governor', 'voting_power')],
        'asset_rules': [('voting_asset', 'voting_power', 'token', 'voting_asset')],
    },
}


def adapter_catalog(networks, components, component_id):
    require(type(component_id) is str and component_id in components, 'unknown component')
    component = components[component_id]
    require(component['network'] in networks, 'unknown network')
    family = networks[component['network']]['family']
    return [{'id': key, 'family': family, 'method_hints': list(methods), 'support_verified': False,
             'execution_authorized': False}
            for key, (f, kinds, methods) in sorted(ADAPTERS.items())
            if f == family and component['kind'] in kinds]


def discover_connections(components, dependencies, profiles, profiles_pin):
    """Return deterministic, bounded suggestions only for declared local edges."""
    validation = review_links(components, dependencies, profiles, profiles_pin, [])
    fps = validation['body']['fingerprints']
    choices, comparisons, suggestions = {}, 0, 0
    for (target, source), edge in sorted(dependencies.items()):
        if source not in fps or target not in fps or source == target or edge['kind'] != 'local':
            continue
        if components[source]['network'] != components[target]['network']:
            continue
        outputs, inputs = profiles[source]['outputs'], profiles[target]['inputs']
        comparisons += len(outputs) * len(inputs)
        require(comparisons <= MAX_COMPARISONS, 'discovery comparison budget exceeded')
        for out, out_desc in sorted(outputs.items()):
            for inp, in_desc in sorted(inputs.items()):
                if out_desc != in_desc:
                    continue
                row = dict(source=source, output=out, target=target, input=inp,
                           source_fingerprint=fps[source], target_fingerprint=fps[target])
                choices.setdefault((target, inp), []).append(row)
                suggestions += 1
                require(suggestions <= MAX_SUGGESTIONS, 'discovery result budget exceeded')
    groups = [{'target': target, 'input': inp, 'choices': rows,
               'requires_selection': True, 'ambiguous': len(rows) > 1}
              for (target, inp), rows in sorted(choices.items())]
    body = {'schema': SCHEMA, 'profiles_pin': profiles_pin, 'groups': groups,
            'comparisons': comparisons, 'auto_connected': False, 'live_code_verified': False,
            'execution_authorized': False, 'settlement_authorized': False}
    return {'body': body, 'report_sha256': digest(body)}


def compile_template(components, dependencies, profiles, profiles_pin, template, bindings):
    """Bind every role explicitly; use exact profile and dependency checks."""
    require(type(template) is str and template in TEMPLATES, 'unknown template')
    spec = TEMPLATES[template]
    require(type(bindings) is dict and set(bindings) == set(spec['roles']), 'template roles')
    require(all(type(cid) is str and cid in components and cid in profiles for cid in bindings.values()), 'unknown role component')
    require(len(set(bindings.values())) == len(bindings), 'duplicate role binding')
    for role, cid in bindings.items():
        require(components[cid]['kind'] in spec['roles'][role], 'role kind mismatch')
    fps = review_links(components, dependencies, profiles, profiles_pin, [])['body']['fingerprints']
    links = [dict(source=bindings[a], output=out, target=bindings[b], input=inp,
                  source_fingerprint=fps[bindings[a]], target_fingerprint=fps[bindings[b]])
             for a, out, b, inp in spec['links']]
    harmony = review_links(components, dependencies, profiles, profiles_pin, links)
    for role, out, unit, asset_role in spec['asset_rules']:
        port = profiles[bindings[role]]['outputs'][out]
        require(port['type'] == 'uint256' and port['unit'] == unit and port['asset'] == bindings[asset_role],
                'template asset role mismatch')
    body = {'schema': SCHEMA, 'template': template, 'bindings': dict(bindings), 'harmony': harmony,
            'template_revision': digest([SCHEMA, template, spec]), 'execution_authorized': False,
            'deployment_authorized': False, 'settlement_authorized': False}
    return {'body': body, 'report_sha256': digest(body)}


def review_product(manifest, manifest_pin, profiles, profiles_pin, template=None, bindings=None):
    """Integration entry point uses the existing project manifest, no second registry."""
    from project_multichain import _parse
    networks, components, dependencies = _parse(manifest, manifest_pin)
    if template is None:
        require(bindings is None, 'unexpected template bindings')
        result = discover_connections(components, dependencies, profiles, profiles_pin)
    else:
        result = compile_template(components, dependencies, profiles, profiles_pin, template, bindings)
    result['body']['manifest_pin'] = manifest_pin
    result['body']['origin_pin'] = manifest['origin_pin']
    result['report_sha256'] = digest(result['body'])
    return result
