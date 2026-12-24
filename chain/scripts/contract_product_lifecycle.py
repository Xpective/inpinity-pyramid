"""Offline catalog, product twin and upgrade impact for the existing Studio.
All inputs are pinned declarations or supplied fixtures, not chain evidence.
No transaction, payment, publishing, runtime or deployment authority.
"""
import heapq
from contract_harmony import digest, require, pin, name, review_links
from contract_product_studio import compile_template

SCHEMA = 'inpinity.product-lifecycle.study.v1'
LIMIT = 1024


def _pinned(value, expected):
    require(pin(expected) and digest(value) == expected, 'declaration pin mismatch')


def review_catalog(rows, catalog_pin):
    """Immutable listing revisions with explicit predecessor and publisher labels.
    Identity, license and audit claims are not independently authenticated.
    """
    require(type(rows) is list and len(rows) <= LIMIT, 'catalog limit')
    _pinned(rows, catalog_pin)
    heads, revisions = {}, {}
    for row in rows:
        require(type(row) is dict and set(row) == {'id','publisher','revision','previous','artifact_pin','interface_pin','license','audit_pin'}, 'listing fields')
        key, publisher, rev = row['id'], row['publisher'], row['revision']
        require(name(key) and name(publisher) and type(rev) is int and 1 <= rev <= LIMIT, 'listing identity')
        require(pin(row['artifact_pin']) and pin(row['interface_pin']), 'listing artifact')
        require(type(row['license']) is str and 0 < len(row['license']) <= 128 and row['license'].isascii() and row['license'].isprintable(), 'license declaration')
        require(row['audit_pin'] == '' or pin(row['audit_pin']), 'audit reference')
        old = heads.get(key)
        require((old is None and rev == 1 and row['previous'] == '') or
                (old is not None and publisher == old['publisher'] and rev == old['revision']+1 and row['previous'] == old['listing_pin']), 'listing history mismatch')
        ident = digest([SCHEMA, 'listing', row])
        require(ident not in revisions, 'duplicate listing')
        entry = dict(row, listing_pin=ident)
        revisions[ident] = entry
        heads[key] = entry
    body = {'schema':SCHEMA,'catalog_pin':catalog_pin,'heads':[heads[k] for k in sorted(heads)],
            'revision_count':len(revisions),'publisher_verified':False,'audit_verified':False,
            'license_verified':False,'trade_authorized':False,'publication_authorized':False}
    return {'body':body,'report_sha256':digest(body)}


def _graph(nodes, links):
    parents = {k:set() for k in nodes}
    followers = {k:set() for k in nodes}
    for row in links:
        a,b = row['source'],row['target']
        require(a in nodes and b in nodes, 'unbound twin endpoint')
        parents[b].add(a); followers[a].add(b)
    degrees = {k:len(v) for k,v in parents.items()}
    ready = [k for k in nodes if degrees[k]==0]; heapq.heapify(ready)
    order = []
    while ready:
        k = heapq.heappop(ready); order.append(k)
        for f in sorted(followers[k]):
            degrees[f]-=1
            if degrees[f]==0:heapq.heappush(ready,f)
    require(len(order)==len(nodes), 'cyclic twin requires explicit iteration design')
    return order,parents


def rehearse_product(components, dependencies, profiles, profiles_pin, template, bindings, scenario, scenario_pin):
    """Recompile template and propagate fixture outcomes; not VM execution."""
    compiled = compile_template(components,dependencies,profiles,profiles_pin,template,bindings)
    nodes = set(bindings.values()); links = compiled['body']['harmony']['body']['links']
    order, parents = _graph(nodes, links)
    require(type(scenario) is dict and set(scenario)=={'product_pin','outcomes'} and scenario['product_pin']==compiled['report_sha256'], 'scenario product pin')
    _pinned(scenario,scenario_pin)
    outcomes = scenario['outcomes']
    require(type(outcomes) is dict and set(outcomes)==nodes and all(v in ('ok','revert','unavailable') for v in outcomes.values()), 'scenario outcomes')
    results = {}
    for k in order:
        blockers = sorted(p for p in parents[k] if results[p]['status']!='FIXTURE_OK')
        status = 'BLOCKED_BY_PARENT' if blockers else 'FIXTURE_'+outcomes[k].upper()
        results[k] = {'component':k,'status':status,'blocked_by':blockers}
    body = {'schema':SCHEMA,'product_pin':compiled['report_sha256'],'scenario_pin':scenario_pin,
            'order':order,'results':[results[k] for k in order],
            'scenario_complete':all(v['status']=='FIXTURE_OK' for v in results.values()),
            'vm_executed':False,'atomicity_verified':False,'balances_verified':False,'deployment_authorized':False}
    return {'body':body,'report_sha256':digest(body)}


def review_upgrade(before, after, before_pin, after_pin):
    """Compare snapshots derived from existing parsed manifests, not a second registry.
    Dependency closure is conservative across removed and new links; never approves.
    """
    def snapshot(doc, expected):
        require(type(doc) is dict and set(doc)=={'origin_pin','components','networks','dependencies','profiles'}, 'snapshot fields')
        _pinned(doc,expected)
        require(pin(doc['origin_pin']), 'origin pin')
        c,n,p,rows=doc['components'],doc['networks'],doc['profiles'],doc['dependencies']
        require(type(c) is dict and 0<len(c)<=LIMIT and type(n) is dict and 0<len(n)<=64 and type(rows) is list and len(rows)<=LIMIT, 'snapshot bounds')
        require(all(name(x) or (type(x) is str and 0<len(x)<=256) for x in c), 'component identity')
        require(all(v['network'] in n for v in c.values()), 'unknown network')
        edges={}
        for row in rows:
            require(type(row) is dict and set(row)=={'caller','target','kind','evidence_pin'}, 'edge fields')
            a,b=row['caller'],row['target']
            require(a in c and b in c and a!=b and (a,b) not in edges, 'invalid dependency')
            local=c[a]['network']==c[b]['network']
            require((local and row['kind']=='local' and row['evidence_pin']=='') or (not local and row['kind'] in ('external-observation','bridge-route') and pin(row['evidence_pin'])), 'invalid dependency kind')
            edges[a,b]=row
        fps=review_links(c,edges,p,digest(p),[])['body']['fingerprints']
        return c,n,edges,fps
    a,an,ae,af=snapshot(before,before_pin); b,bn,be,bf=snapshot(after,after_pin)
    require(before['origin_pin']==after['origin_pin'], 'project origin changed')
    networks={k for k in an.keys()|bn.keys() if an.get(k)!=bn.get(k)}
    changed={k for k in a.keys()|b.keys() if a.get(k)!=b.get(k) or af.get(k)!=bf.get(k) or (a.get(k) or b[k])['network'] in networks}
    changed_edges={e for e in ae.keys()|be.keys() if ae.get(e)!=be.get(e)}
    for edge in changed_edges: changed.update(edge)
    reverse={}
    for caller,target in ae.keys()|be.keys():reverse.setdefault(target,set()).add(caller)
    affected=set(changed); pending=list(sorted(changed))
    while pending:
        for caller in sorted(reverse.get(pending.pop(),())):
            if caller not in affected:affected.add(caller);pending.append(caller)
    body={'schema':SCHEMA,'before_pin':before_pin,'after_pin':after_pin,'changed':sorted(changed),'affected':sorted(affected),
          'changed_networks':sorted(networks),'changed_dependencies':[list(e) for e in sorted(changed_edges)],
          'review_required':bool(affected),'upgrade_authorized':False,'compatibility_proven':False}
    return {'body':body,'report_sha256':digest(body)}


def review_manifest_upgrade(before, before_pin, before_profiles, before_profiles_pin, after, after_pin, after_profiles, after_profiles_pin):
    from project_multichain import _parse
    def convert(manifest, manifest_pin, profiles, profiles_pin):
        _pinned(profiles,profiles_pin)
        networks,components,dependencies=_parse(manifest,manifest_pin)
        return {'origin_pin':manifest['origin_pin'],'components':components,'networks':networks,
                'dependencies':[dependencies[k] for k in sorted(dependencies)],'profiles':profiles}
    require(before['origin_network']==after['origin_network'], 'origin network changed')
    a=convert(before,before_pin,before_profiles,before_profiles_pin)
    b=convert(after,after_pin,after_profiles,after_profiles_pin)
    return review_upgrade(a,b,digest(a),digest(b))
