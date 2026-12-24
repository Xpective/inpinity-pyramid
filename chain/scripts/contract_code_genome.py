"""V18 local source fragments, private vault envelopes and static function graph.
Public source authority stays in the existing catalogue. No execution, publication,
network storage, key distribution or authorization service is provided.
"""
import ast
import hashlib
import json
import io
import os
import re
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
from cryptography.exceptions import InvalidTag
from contract_bundle_archive import _put, _read, _root
from contract_code_merkle import _body, _leaf, _tree, _path, _sides, MAX_BYTES
from contract_community_library import _connection, _json, _id
from contract_community_intelligence import _revision
from contract_harmony import digest, pin, require

SCHEMA = 'inpinity.code-genome.study.v1'
CHUNK = 4096
MAX_FUNCTIONS = 256


def _hash(raw):
    return hashlib.sha256(raw).hexdigest()


def _pieces(raw):
    require(type(raw) is bytes and 0 < len(raw) <= MAX_BYTES, 'source budget')
    return [raw[i:i+CHUNK] for i in range(0, len(raw), CHUNK)]


def _fragment_rows(doc):
    files = []
    for name, source in sorted(doc['scripts'].items()):
        raw = source.encode('utf-8')
        chunks = [dict(index=i, sha256=_hash(p), bytes=len(p)) for i,p in enumerate(_pieces(raw))]
        files.append(dict(name=name, sha256=_hash(raw), bytes=len(raw), chunks=chunks,
                          root=_tree([_leaf(r) for r in chunks]).hex()))
    return files


def _fragment_manifest(publication, doc):
    base = _body(publication, doc)
    files = _fragment_rows(doc)
    body = dict(schema=SCHEMA, publication=publication, source_manifest_pin=digest(base),
                chunk_size=CHUNK, files=files)
    return dict(body=body, manifest_pin=digest(body))


def archive_fragments(database, publication, roots):
    require(type(roots) in (list, tuple) and 2 <= len(roots) <= 8, 'replica bounds')
    paths = [_root(r) for r in roots]
    require(len({(p.stat().st_dev,p.stat().st_ino) for p in paths}) == len(paths), 'duplicate replica')
    with _connection(database) as c:
        _, doc = _revision(c, publication, True)
        manifest = _fragment_manifest(publication, doc)
    for path in paths:
        for source in doc['scripts'].values():
            for piece in _pieces(source.encode('utf-8')):
                require(_put(path,piece) == _hash(piece), 'fragment mismatch')
    with _connection(database) as c:
        _revision(c, publication, True)
    return manifest


def open_fragments(database, manifest, expected, filename, roots):
    require(type(manifest) is dict and set(manifest) == {'body','manifest_pin'} and pin(expected)
            and digest(manifest['body']) == manifest['manifest_pin'] == expected, 'fragment manifest pin')
    require(type(roots) in (list,tuple) and 1 <= len(roots) <= 8, 'replica bounds')
    body = manifest['body']
    with _connection(database) as c:
        _, doc = _revision(c, body['publication'], True)
        require(_fragment_manifest(body['publication'],doc) == manifest, 'catalogue fragment mismatch')
        rows = [r for r in body['files'] if r['name'] == filename]
        require(len(rows) == 1, 'unknown file')
        row = rows[0]; pieces = []
        for chunk in row['chunks']:
            for root in roots:
                try:
                    p = _read(root,chunk['sha256'])
                    require(len(p) == chunk['bytes'], 'fragment length')
                    pieces.append(p); break
                except (OSError,ValueError):
                    continue
            else:
                raise ValueError('no valid fragment replica')
        raw = b''.join(pieces)
        require(len(raw) == row['bytes'] and _hash(raw) == row['sha256'] and raw == doc['scripts'][filename].encode('utf-8'), 'source mismatch')
        return raw.decode('utf-8')



def _fragment_file(manifest, expected, filename):
    require(type(manifest) is dict and set(manifest) == {'body','manifest_pin'} and pin(expected)
            and digest(manifest['body']) == manifest['manifest_pin'] == expected, 'fragment manifest pin')
    b = manifest['body']
    require(b['schema'] == SCHEMA and b['chunk_size'] == CHUNK and pin(b['publication']) and pin(b['source_manifest_pin']), 'fragment manifest identity')
    rows = [r for r in b['files'] if r['name'] == filename]
    require(len(rows) == 1, 'unknown file')
    row = rows[0]; chunks = row['chunks']
    require(type(chunks) is list and 1 <= len(chunks) <= MAX_BYTES//CHUNK, 'chunk count')
    require(all(type(r) is dict and set(r) == {'index','sha256','bytes'} and type(r['index']) is int and r['index'] == i
                and pin(r['sha256']) and type(r['bytes']) is int and 1 <= r['bytes'] <= CHUNK
                and (i == len(chunks)-1 or r['bytes'] == CHUNK) for i,r in enumerate(chunks)), 'chunk descriptor')
    require(sum(r['bytes'] for r in chunks) == row['bytes'] and _tree([_leaf(r) for r in chunks]).hex() == row['root'], 'chunk root')
    return row


def fragment_proof(manifest, expected, filename, index):
    row = _fragment_file(manifest,expected,filename); chunks = row['chunks']
    require(type(index) is int and 0 <= index < len(chunks), 'fragment index')
    return dict(manifest_pin=expected, filename=filename, chunk=chunks[index],
                siblings=_path([_leaf(r) for r in chunks],index))


def verify_fragment(manifest, expected, witness, raw):
    require(type(witness) is dict and set(witness) == {'manifest_pin','filename','chunk','siblings'} and witness['manifest_pin'] == expected, 'fragment proof fields')
    row = _fragment_file(manifest,expected,witness['filename']); chunk = witness['chunk']; i = chunk['index']
    require(type(i) is int and 0 <= i < len(row['chunks']) and chunk == row['chunks'][i], 'fragment identity')
    require(type(raw) is bytes and len(raw) == chunk['bytes'] and _hash(raw) == chunk['sha256'], 'fragment bytes')
    sides = _sides(len(row['chunks']),i); siblings = witness['siblings']
    require(type(siblings) is list and len(siblings) == len(sides) and all(pin(v) for v in siblings), 'fragment proof shape')
    from contract_code_merkle import _parent
    node = _leaf(chunk)
    for side,h in zip(sides,siblings):
        sibling = bytes.fromhex(h); node = _parent(sibling,node) if side == 'left' else _parent(node,sibling)
    require(node.hex() == row['root'], 'fragment proof mismatch')
    return True


def _scope(scope):
    require(type(scope) is dict and set(scope) == {'owner','project','revision'} and all(_id(scope[k]) for k in ('owner','project'))
            and type(scope['revision']) is int and 1 <= scope['revision'] <= 2**53-1, 'private scope')
    return _json([SCHEMA,'private-vault',scope]).encode('ascii')


def seal_private(source, scope, key):
    """AES-256-GCM; caller supplies a secret 32-byte key outside this module.
    No deterministic private plaintext fingerprint or public deduplication.
    """
    require(type(source) is str and type(key) is bytes and len(key) == 32, 'private source or key')
    raw = source.encode('utf-8'); require(0 < len(raw) <= MAX_BYTES, 'private source budget')
    aad = _scope(scope); nonce = os.urandom(12)
    body = dict(schema=SCHEMA, scope=dict(scope), nonce=nonce.hex(), ciphertext=AESGCM(key).encrypt(nonce,raw,aad).hex())
    return dict(body=body, envelope_pin=digest(body))


def open_private(envelope, expected, scope, key):
    require(type(envelope) is dict and set(envelope) == {'body','envelope_pin'} and pin(expected)
            and type(key) is bytes and len(key) == 32, 'private envelope or key')
    b = envelope['body']; aad = _scope(scope)
    require(type(b) is dict and set(b) == {'schema','scope','nonce','ciphertext'} and b['schema'] == SCHEMA and b['scope'] == scope, 'private scope mismatch')
    require(type(b['nonce']) is str and re.fullmatch('[a-f0-9]{24}',b['nonce']) is not None, 'nonce')
    ct = b['ciphertext']; require(type(ct) is str and 34 <= len(ct) <= 2*(MAX_BYTES+16) and len(ct)%2 == 0 and re.fullmatch('[a-f0-9]+',ct) is not None, 'ciphertext')
    require(digest(b) == envelope['envelope_pin'] == expected, 'envelope pin')
    try:
        return AESGCM(key).decrypt(bytes.fromhex(b['nonce']),bytes.fromhex(ct),aad).decode('utf-8')
    except (InvalidTag,UnicodeError) as e:
        raise ValueError('private envelope authentication failed') from e



def _private_root(root):
    p = _root(root)
    require(p.stat().st_mode & 0o077 == 0, 'private directory must exclude group and other users')
    return p


def store_private(root, source, scope, key):
    """Store only an authenticated encrypted envelope, in a separate private root."""
    root = _private_root(root); envelope = seal_private(source,scope,key)
    object_pin = _put(root,_json(envelope).encode('ascii'))
    return dict(object_pin=object_pin,envelope_pin=envelope['envelope_pin'])


def recover_private(root, reference, expected_object, expected_envelope, scope, key):
    require(type(reference) is dict and set(reference) == {'object_pin','envelope_pin'} and pin(expected_object)
            and pin(expected_envelope) and reference == dict(object_pin=expected_object,envelope_pin=expected_envelope), 'private reference mismatch')
    raw = _read(_private_root(root),expected_object); envelope = json.loads(raw)
    require(_json(envelope).encode('ascii') == raw, 'private canonical bytes')
    return open_private(envelope,expected_envelope,scope,key)


def function_graph(database, publication):
    """Static top-level Python function inventory; name references are hints only.
    No import, invocation, semantic call resolution or automatic composition.
    """
    with _connection(database) as c:
        _, doc = _revision(c, publication, True)
        nodes, edges, skipped = [], [], []
        for filename, source in sorted(doc['scripts'].items()):
            if not filename.endswith('.py'):
                skipped.append(filename); continue
            try:
                module = ast.parse(source)
            except (SyntaxError,RecursionError) as e:
                raise ValueError('invalid Python source') from e
            funcs = [n for n in module.body if isinstance(n,(ast.FunctionDef,ast.AsyncFunctionDef))]
            require(len(nodes)+len(funcs) <= MAX_FUNCTIONS and len({n.name for n in funcs}) == len(funcs), 'function bounds or duplicate name')
            ids = {n.name:digest([SCHEMA,'function',publication,filename,n.name,ast.dump(n,include_attributes=False)]) for n in funcs}
            for n in funcs:
                nodes.append(dict(id=ids[n.name],filename=filename,name=n.name,line=n.lineno,end_line=n.end_lineno,
                                  file_sha256=_hash(source.encode('utf-8')),syntax_pin=digest(ast.dump(n,include_attributes=False))))
                for name in sorted({x.func.id for x in ast.walk(n) if isinstance(x,ast.Call) and isinstance(x.func,ast.Name) and x.func.id in ids}):
                    edges.append(dict(source=ids[n.name],target=ids[name],kind='syntactic-name-reference'))
        body = dict(schema=SCHEMA,publication=publication,source_manifest_pin=digest(_body(publication,doc)),nodes=nodes,edges=edges,
                    skipped=skipped,execution_authorized=False,semantic_resolution_verified=False)
        return dict(body=body,graph_pin=digest(body))


def function_context(database, publication, graph_pin, function_id):
    """Return exact source segment and static dependency hints, never execute it."""
    g = function_graph(database,publication)
    require(pin(graph_pin) and g['graph_pin'] == graph_pin and pin(function_id), 'function graph pin')
    matches = [n for n in g['body']['nodes'] if n['id'] == function_id]
    require(len(matches) == 1, 'unknown function')
    n = matches[0]
    with _connection(database) as c:
        _, doc = _revision(c,publication,True); source = doc['scripts'][n['filename']]
        require(_hash(source.encode('utf-8')) == n['file_sha256'], 'source changed')
        f = next(x for x in ast.parse(source).body if isinstance(x,(ast.FunctionDef,ast.AsyncFunctionDef)) and x.name == n['name'])
        # Include decorators and all original line endings, even for multiline functions.
        start = min([f.lineno]+[x.lineno for x in f.decorator_list]); segment = ''.join(io.StringIO(source,newline='').readlines()[start-1:f.end_lineno])
        require(digest(ast.dump(f,include_attributes=False)) == n['syntax_pin'], 'function changed')
        return dict(node=n,source=segment,graph_pin=graph_pin,dependencies=[e for e in g['body']['edges'] if e['source']==function_id],execution_authorized=False)
