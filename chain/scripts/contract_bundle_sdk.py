"""Editable product-bundle SDK. Offline proposals only, never sign or deploy."""
import argparse
import copy
import json
from pathlib import Path
from contract_event_reader import load_json
from contract_harmony import digest, require
from project_multichain import SCHEMA as MANIFEST_SCHEMA, network_id, component_id, _parse
from contract_product_studio import TEMPLATES, compile_template, review_product
from contract_product_lifecycle import rehearse_product, review_manifest_upgrade
from contract_product_guardian import SCHEMA as GUARDIAN_SCHEMA

SCHEMA = 'inpinity.product-bundle.study.v1'


def starter(template):
    require(type(template) is str and template in TEMPLATES, 'unknown template')
    spec = TEMPLATES[template]
    def network(family, reference, capabilities):
        return {'family':family,'reference':reference,'genesis_hash':digest(['fixture',family]),
                'runtime_version':'fixture-v1','capability_pin':digest(['fixture-capabilities',family]),
                'capabilities':capabilities}
    origin = network('cosmos','inpinity-fixture-1',['bank-read','event-read','module-read'])
    target = network('evm','31337',['contract-read','event-read'])
    origin_id, net = network_id(origin), network_id(target)
    components, profiles, bindings, dependencies = [], {}, {}, []
    for i,(role,kinds) in enumerate(spec['roles'].items(),1):
        cid = component_id(net,role)
        bindings[role] = cid
        artifact, interface = digest(['fixture-artifact',role]), digest(['fixture-interface',role])
        components.append({'id':role,'network':net,'kind':kinds[0],
                           'locator':'0x'+format(i,'040x'),'version':'fixture-v1',
                           'artifact':artifact,'interface':interface})
        profiles[cid] = {'artifact_pin':artifact,'interface_pin':interface,'code_sha256':digest(['fixture-code',role]),
                         'abi_sha256':digest(['fixture-abi',role]),'inputs':{},'outputs':{}}
    rules = {(r,o):(u,bindings[a]) for r,o,u,a in spec['asset_rules']}
    for a,out,b,inp in spec['links']:
        x,y = bindings[a],bindings[b]
        unit,asset = rules.get((a,out),('raw',''))
        port = {'type':'uint256','unit':unit,'asset':asset,'decimals':18 if unit=='token' else 0}
        profiles[x]['outputs'][out] = port
        profiles[y]['inputs'][inp] = copy.deepcopy(port)
        edge = {'caller':y,'target':x,'kind':'local','evidence_pin':''}
        if edge not in dependencies: dependencies.append(edge)
    manifest = {'schema':MANIFEST_SCHEMA,'origin_pin':digest(['fixture-origin',template]),
                'origin_network':origin_id,'networks':[origin,target],'components':components,'dependencies':dependencies}
    return {'schema':SCHEMA,'mode':'offline-draft','template':template,'manifest':manifest,
            'profiles':profiles,'bindings':bindings}


def review(bundle):
    require(type(bundle) is dict and set(bundle)=={'schema','mode','template','manifest','profiles','bindings'}, 'bundle fields')
    require(bundle['schema']==SCHEMA and bundle['mode']=='offline-draft','offline draft only')
    m,p,b = bundle['manifest'],bundle['profiles'],bundle['bindings']
    report = review_product(m,digest(m),p,digest(p),bundle['template'],b)
    body = {'schema':SCHEMA,'bundle_pin':digest(bundle),'product':digest([GUARDIAN_SCHEMA,'product',m['origin_network'],m['origin_pin']]),
            'manifest_pin':digest(m),'profiles_pin':digest(p),'report':report,'fixture_or_unverified_declaration':True,
            'live_code_verified':False,'signing_authorized':False,'execution_authorized':False,'deployment_authorized':False}
    return {'body':body,'report_sha256':digest(body)}


def simulate(bundle, failures=None):
    reviewed=review(bundle)
    m,p,b = bundle['manifest'],bundle['profiles'],bundle['bindings']
    _,c,d = _parse(m,digest(m))
    compiled=compile_template(c,d,p,digest(p),bundle['template'],b)
    failures={} if failures is None else failures
    require(type(failures) is dict and set(failures)<=set(b) and all(v in ('revert','unavailable') for v in failures.values()),'fixture outcomes')
    scenario={'product_pin':compiled['report_sha256'],'outcomes':{cid:failures.get(role,'ok') for role,cid in b.items()}}
    result=rehearse_product(c,d,p,digest(p),bundle['template'],b,scenario,digest(scenario))
    return {'bundle_review_pin':reviewed['report_sha256'],'simulation':result,'vm_executed':False,'execution_authorized':False}


def compare(before,after):
    review(before); review(after)
    a,b=before['manifest'],after['manifest']; ap,bp=before['profiles'],after['profiles']
    return review_manifest_upgrade(a,digest(a),ap,digest(ap),b,digest(b),bp,digest(bp))


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest='command',required=True)
    i=sub.add_parser('init'); i.add_argument('template',choices=sorted(TEMPLATES)); i.add_argument('output',type=Path)
    for command in ('review','simulate'):
        s=sub.add_parser(command);s.add_argument('bundle',type=Path)
        if command=='simulate':s.add_argument('--failures',type=Path)
    c=sub.add_parser('compare');c.add_argument('before',type=Path);c.add_argument('after',type=Path)
    args=parser.parse_args()
    try:
        if args.command=='init':
            doc=starter(args.template); review(doc)
            with args.output.open('x',encoding='utf-8') as f:json.dump(doc,f,indent=2,sort_keys=True);f.write('\n')
            result={'created':str(args.output),'mode':'offline-draft'}
        elif args.command=='review':result=review(load_json(args.bundle))
        elif args.command=='simulate':result=simulate(load_json(args.bundle),load_json(args.failures) if args.failures else None)
        else:result=compare(load_json(args.before),load_json(args.after))
    except (ValueError,TypeError,KeyError,OSError) as exc:parser.exit(2,f'Review rejected: {exc}\n')
    print(json.dumps(result,sort_keys=True,indent=2,allow_nan=False))


if __name__=='__main__':main()
