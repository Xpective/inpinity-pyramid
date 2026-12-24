"""Local content-addressed replicas of explicitly public revisions only.
Not a distributed storage protocol, availability proof, or publication authority.
"""
import hashlib
import json
import os
from pathlib import Path
import stat
import tempfile
from contract_community_library import _connection, _json, _validate
from contract_community_intelligence import _revision
from contract_harmony import digest, pin, require

SCHEMA = 'inpinity.bundle-archive.study.v1'
MAX_OBJECT = 4 * 1024 * 1024


def _hash(raw):
    return hashlib.sha256(raw).hexdigest()


def _root(path):
    p = Path(path)
    require(p.is_dir() and not p.is_symlink(), 'existing trusted replica directory required')
    return p.resolve()


def _read(root, key):
    require(pin(key), 'invalid object key')
    fd = os.open(_root(root)/key, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, 'rb') as stream:
        require(stat.S_ISREG(os.fstat(stream.fileno()).st_mode), 'not regular object')
        raw = stream.read(MAX_OBJECT+1)
    require(0 < len(raw) <= MAX_OBJECT and _hash(raw)==key, 'object integrity')
    return raw


def _put(root, raw):
    root=_root(root); key=_hash(raw)
    require(0 < len(raw)<=MAX_OBJECT, 'object budget')
    fd,tmp=tempfile.mkstemp(prefix='.pending-',dir=root)
    try:
        with os.fdopen(fd,'wb') as stream:
            stream.write(raw);stream.flush();os.fsync(stream.fileno())
        try: os.link(tmp,root/key)
        except FileExistsError: pass
        require(_read(root,key)==raw,'object conflict')
        directory=os.open(root,os.O_RDONLY | os.O_DIRECTORY)
        try:os.fsync(directory)
        finally:os.close(directory)
    finally:os.unlink(tmp)
    return key


def archive(database, publication, roots):
    """Export exact active public revision. Roots are trusted operator directories."""
    require(type(roots) in (list,tuple) and 2<=len(roots)<=8,'replica count')
    paths=[_root(r) for r in roots]
    require(len({(p.stat().st_dev,p.stat().st_ino) for p in paths})==len(paths),'duplicate replica directory')
    with _connection(database) as c:
        _,document=_revision(c,publication,True)
        actual,review,content=_validate(document)
        raw=_json(document).encode('ascii')
        require(actual==publication,'publication mismatch')
    key=_hash(raw)
    for path in paths:require(_put(path,raw)==key,'replica digest')
    body=dict(schema=SCHEMA,publication=publication,object_sha256=key,bytes=len(raw),
              review_pin=review,content_pin=content,replica_count=len(paths),
              historical_copy=True,distributed_availability_proven=False)
    return dict(body=body,manifest_pin=digest(body))


def recover(database,manifest,expected_pin,roots):
    """Current AI use needs current catalogue membership as well as object hash.
    A stale external manifest cannot authorize a withdrawn revision.
    """
    require(type(manifest) is dict and set(manifest)=={'body','manifest_pin'},'manifest fields')
    b=manifest['body'];require(pin(expected_pin) and digest(b)==manifest['manifest_pin']==expected_pin,'manifest pin')
    require(b['schema']==SCHEMA and type(roots) in (list,tuple) and 1<=len(roots)<=8,'recovery bounds')
    with _connection(database) as c:
        _,current=_revision(c,b['publication'],True)
        _,review,content=_validate(current)
        require(review==b['review_pin'] and content==b['content_pin'],'catalogue mismatch')
    errors=[]
    for r in roots:
        try:
            raw=_read(r,b['object_sha256']);require(len(raw)==b['bytes'],'object length')
            doc=json.loads(raw);require(doc==current and _json(doc).encode('ascii')==raw,'object/publication mismatch')
            return dict(document=doc,publication=b['publication'],manifest_pin=expected_pin,
                        trust='untrusted-source-data',execution_authorized=False)
        except (OSError,ValueError) as e:errors.append(str(e))
    raise ValueError('no valid replica available')
