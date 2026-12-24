"""V17: recover exact public source bytes using content addresses and ordered Merkle proofs.
Compatible tree shape with knowledge.merkle Accumulator (not a consensus proof).
An independently trusted manifest pin is necessary. Hashes are not reversible.
"""
import argparse
import hashlib
import json
from pathlib import Path
from contract_bundle_archive import _put, _read, _root
from contract_community_library import _connection
from contract_community_intelligence import _revision
from contract_harmony import digest, pin, require

SCHEMA='inpinity.code-merkle.study.v1'
MAX_FILES=32
MAX_BYTES=262144


def _hash(raw):return hashlib.sha256(raw).digest()
def _leaf(row):return _hash(b'\x00'+json.dumps(row,sort_keys=True,ensure_ascii=False,separators=(',',':'),allow_nan=False).encode('utf-8'))
def _parent(a,b):return _hash(b'\x01'+a+b)
def _split(n):return 1 << ((n-1).bit_length()-1)
def _tree(nodes):
    if len(nodes)==1:return nodes[0]
    k=_split(len(nodes));return _parent(_tree(nodes[:k]),_tree(nodes[k:]))


def _path(nodes,i):
    if len(nodes)==1:return []
    k=_split(len(nodes))
    if i<k:return _path(nodes[:k],i)+[_tree(nodes[k:]).hex()]
    return _path(nodes[k:],i-k)+[_tree(nodes[:k]).hex()]


def _sides(n,i):
    if n==1:return []
    k=_split(n)
    if i<k:return _sides(k,i)+['right']
    return _sides(n-k,i-k)+['left']


def _rows(doc):
    return [dict(name=name,sha256=_hash(source.encode('utf-8')).hex(),bytes=len(source.encode('utf-8'))) for name,source in sorted(doc['scripts'].items())]


def _body(publication,doc):
    rows=_rows(doc);require(1<=len(rows)<=MAX_FILES and sum(x['bytes'] for x in rows)<=MAX_BYTES,'file bounds')
    return dict(schema=SCHEMA,publication=publication,algorithm='sha256-ordered-v1',count=len(rows),root=_tree([_leaf(x) for x in rows]).hex())


def archive(database,publication,roots):
    """Store exact UTF-8 bytes for each public file; duplicate bytes deduplicate.
    Existing catalogue remains authority. Interrupted writes leave only inert objects.
    """
    require(type(roots) in (list,tuple) and 2<=len(roots)<=8,'replica bounds')
    paths=[_root(r) for r in roots]
    require(len({(p.stat().st_dev,p.stat().st_ino) for p in paths})==len(paths),'duplicate replica directory')
    with _connection(database) as c:
        _,doc=_revision(c,publication,True);body=_body(publication,doc);rows=_rows(doc)
    for p in paths:
        for row in rows:require(_put(p,doc['scripts'][row['name']].encode('utf-8'))==row['sha256'],'object mismatch')
    with _connection(database) as c:_revision(c,publication,True)
    return dict(body=body,manifest_pin=digest(body),files=rows)


def _manifest(m,expected):
    require(type(m) is dict and set(m)=={'body','manifest_pin','files'},'manifest fields')
    b=m['body'];rows=m['files']
    require(type(b) is dict and set(b)=={'schema','publication','algorithm','count','root'} and b['schema']==SCHEMA and b['algorithm']=='sha256-ordered-v1','manifest schema')
    require(pin(expected) and digest(b)==m['manifest_pin']==expected and pin(b['publication']) and pin(b['root']),'manifest pin')
    require(type(rows) is list and type(b['count']) is int and 1<=len(rows)==b['count']<=MAX_FILES,'manifest count')
    for r in rows:
        require(type(r) is dict and set(r)=={'name','sha256','bytes'} and type(r['name']) is str and 0<len(r['name'])<=84 and '/' not in r['name'] and '\\' not in r['name'] and '..' not in r['name'] and pin(r['sha256']) and type(r['bytes']) is int and 0<r['bytes']<=MAX_BYTES,'file descriptor')
    require([r['name'] for r in rows]==sorted({r['name'] for r in rows}) and sum(r['bytes'] for r in rows)<=MAX_BYTES,'manifest order or budget')
    require(_tree([_leaf(r) for r in rows]).hex()==b['root'],'manifest root')
    return b,rows


def proof(manifest,expected,name):
    b,rows=_manifest(manifest,expected)
    matches=[i for i,r in enumerate(rows) if r['name']==name];require(len(matches)==1,'file missing')
    i=matches[0]
    return dict(manifest_pin=expected,index=i,file=rows[i],siblings=_path([_leaf(r) for r in rows],i))


def verify_proof(b,expected,witness,raw):
    # Compact proof: no other file descriptors or file contents needed.
    require(type(b) is dict and set(b)=={'schema','publication','algorithm','count','root'} and b['schema']==SCHEMA and b['algorithm']=='sha256-ordered-v1' and pin(expected) and digest(b)==expected and pin(b['publication']) and pin(b['root']) and type(b['count']) is int and 1<=b['count']<=MAX_FILES,'trusted manifest header required')
    require(type(witness) is dict and set(witness)=={'manifest_pin','index','file','siblings'} and witness['manifest_pin']==expected,'proof fields')
    i=witness['index'];require(type(i) is int and 0<=i<b['count'],'proof index')
    r=witness['file'];require(type(r) is dict and set(r)=={'name','sha256','bytes'} and type(r['name']) is str and 0<len(r['name'])<=84 and type(r['bytes']) is int and 0<r['bytes']<=MAX_BYTES and pin(r['sha256']),'file descriptor')
    require(type(raw) is bytes and len(raw)==r['bytes'] and _hash(raw).hex()==r['sha256'],'file bytes mismatch')
    sides=_sides(b['count'],i);siblings=witness['siblings']
    require(type(siblings) is list and len(siblings)==len(sides) and all(pin(s) for s in siblings),'proof shape')
    node=_leaf(r)
    for side,s in zip(sides,siblings):
        sibling=bytes.fromhex(s);node=_parent(sibling,node) if side=='left' else _parent(node,sibling)
    require(node.hex()==b['root'],'Merkle proof mismatch')
    return True


def verify_file(manifest,expected,witness,raw):
    b,rows=_manifest(manifest,expected)
    require(verify_proof(b,expected,witness,raw) and witness['file']==rows[witness['index']],'manifest file mismatch')
    return True


def open_source(database,manifest,expected,witness,roots):
    """Recover for a human/editor, without executing. Withdrawn versions fail closed."""
    b,rows=_manifest(manifest,expected)
    require(type(roots) in (list,tuple) and 1<=len(roots)<=8,'replica bounds')
    with _connection(database) as c:
        _,doc=_revision(c,b['publication'],True)
        require(_body(b['publication'],doc)==b and _rows(doc)==rows,'catalogue root mismatch')
        name=witness['file']['name'];require(name in doc['scripts'],'unknown script')
        for root in roots:
            try:
                raw=_read(root,witness['file']['sha256']);verify_file(manifest,expected,witness,raw)
                require(raw==doc['scripts'][name].encode('utf-8'),'source/catalogue mismatch')
                return raw.decode('utf-8')
            except (OSError,ValueError):continue
    raise ValueError('no valid source replica')


def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest='cmd',required=True)
    a=sub.add_parser('archive');a.add_argument('database');a.add_argument('publication');a.add_argument('roots',nargs='+')
    a=sub.add_parser('open');a.add_argument('database');a.add_argument('manifest',type=Path);a.add_argument('expected_pin');a.add_argument('filename');a.add_argument('roots',nargs='+');a.add_argument('--output',type=Path)
    x=p.parse_args()
    if x.cmd=='archive':print(json.dumps(archive(x.database,x.publication,x.roots),indent=2));return
    m=json.loads(x.manifest.read_text());w=proof(m,x.expected_pin,x.filename);s=open_source(x.database,m,x.expected_pin,w,x.roots)
    if x.output:
        with x.output.open('xb') as f:f.write(s.encode('utf-8'))
    else:
        import sys
        sys.stdout.buffer.write(s.encode('utf-8'))

if __name__=='__main__':main()
