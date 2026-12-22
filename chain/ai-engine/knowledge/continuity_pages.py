"""Content-addressed pages for the existing offline study passports.

No mutable HEAD, chain writes, private databases or active AI state.
A separately retained page pin selects one lineage; forks are not resolved here.
"""
import json
import os
from pathlib import Path
import tempfile

from knowledge import continuity as c

PAGE = "inpinity.knowledge-continuity.page.v1"
MAX_ROWS = 128
MAX_PAGE_BYTES = 256 * 1024
MAX_CONTENT_BYTES = c.MAX_BYTES
DEFAULT_SCAN = 4096
MAX_SCAN = 1000000


def directory(root, kind, create=False):
    root = Path(root)
    if create:
        root.mkdir(mode=0o700, exist_ok=True)
    if root.is_symlink() or not root.is_dir():
        raise ValueError("archive root")
    path = root / kind
    if create:
        path.mkdir(mode=0o700, exist_ok=True)
    if path.is_symlink() or not path.is_dir():
        raise ValueError("archive directory")
    return path


def location(root, kind, digest, create=False):
    if not c.hash_ok(digest):
        raise ValueError("invalid object pin")
    return directory(root,kind,create)/(digest+".json")


def read(root, kind, digest):
    path = location(root,kind,digest)
    if path.is_symlink() or not path.is_file():
        raise ValueError("missing or invalid archive object")
    limit = MAX_PAGE_BYTES if kind=="pages" else MAX_CONTENT_BYTES
    with path.open("rb") as stream:
        raw = stream.read(limit+1)
    if not 0 < len(raw) <= limit:
        raise ValueError("object byte budget")
    obj = json.loads(raw)
    if c.canonical(obj) != raw:
        raise ValueError("noncanonical archive object")
    domain = PAGE if kind=="pages" else c.CONTENT
    if c.pin(domain,obj) != digest:
        raise ValueError("archive object pin mismatch")
    return obj


def publish_object(root,kind,digest,obj):
    domain = PAGE if kind=="pages" else c.CONTENT
    limit = MAX_PAGE_BYTES if kind=="pages" else MAX_CONTENT_BYTES
    raw = c.canonical(obj)
    if len(raw)>limit or c.pin(domain,obj)!=digest:
        raise ValueError("object size or digest")
    path = location(root,kind,digest,True)
    with tempfile.NamedTemporaryFile(dir=path.parent) as tmp:
        tmp.write(raw)
        tmp.flush()
        os.fsync(tmp.fileno())
        try:
            os.link(tmp.name,path)
        except FileExistsError:
            pass
    if c.canonical(read(root,kind,digest))!=raw:
        raise ValueError("conflicting archive object")


def page(root,digest):
    p=read(root,"pages",digest)
    if (not isinstance(p,dict) or set(p)!={"schema","index","previous_page_sha256","passports"}
            or p["schema"]!=PAGE or type(p["index"]) is not int
            or not 1<=p["index"]<=c.MAX_HEIGHT
            or not isinstance(p["passports"],list) or not 1<=len(p["passports"])<=MAX_ROWS
            or (p["index"]==1 and p["previous_page_sha256"]!="")
            or (p["index"]>1 and not c.hash_ok(p["previous_page_sha256"]))):
        raise ValueError("invalid page envelope")
    return p


def check_passport(p,previous):
    actual=c.receipt(p["chain_id"],p["genesis_root"],p["window_end"],p["content_sha256"],previous)
    if c.canonical(actual)!=c.canonical(p):
        raise ValueError("passport lineage mismatch")


def verify(root,expected_tail,*,window=None,scan_limit=DEFAULT_SCAN):
    """Walk backwards with bounded memory; verify all ancestry before returning.

    The external tail selects a branch. No claim of latest/unique history.
    A lookup is linear in pages, not an authenticated random-access index.
    """
    if type(scan_limit) is not int or not 1<=scan_limit<=MAX_SCAN or not c.hash_ok(expected_tail):
        raise ValueError("scan budget or external tail")
    if window is not None:
        c.height(window)
    digest=expected_tail
    count=rows=0
    later=None
    wanted=None
    tip=None
    expected_index=None
    cached_pin=None
    cached_content=None
    # Only one replayed content is cached. Nonconsecutive repeats are
    # still verified. No unbounded set of historical objects is retained.
    while digest:
        if count>=scan_limit:
            raise ValueError("scan budget exhausted")
        p=page(root,digest)
        if expected_index is None:
            expected_index=p["index"]
            tip=p["passports"][-1]
        if p["index"]!=expected_index:
            raise ValueError("page sequence mismatch")
        for r in reversed(p["passports"]):
            if not isinstance(r,dict):
                raise ValueError("invalid passport")
            if later is not None:
                check_passport(later,r)
            h=r["content_sha256"]
            if h!=cached_pin:
                cached_content=read(root,"content",h)
                c.restore_content(cached_content,h)
                cached_pin=h
            if window is not None and r["window_end"]==window:
                wanted={"passport":r,"content":cached_content}
            later=r
            rows+=1
        count+=1
        expected_index-=1
        digest=p["previous_page_sha256"]
    if expected_index!=0 or later is None:
        raise ValueError("truncated archive lineage")
    check_passport(later,None)
    if window is not None and wanted is None:
        raise ValueError("requested window not recorded")
    return {"tail_page_sha256":expected_tail,"pages":count,"passports":rows,
            "tip":tip,"selected":wanted,"stored_on_chain":False,"active_knowledge":False}


def append(root,entries,expected_previous="",*,scan_limit=DEFAULT_SCAN):
    """Publish one bounded page from already-built study entries.

    Previous history and every new entry are semantically replayed first.
    A failed publication can leave unreferenced blobs; no head is changed.
    """
    if not isinstance(entries,list) or not 1<=len(entries)<=MAX_ROWS:
        raise ValueError("page row budget")
    if expected_previous:
        prior=verify(root,expected_previous,scan_limit=scan_limit)
        previous=prior["tip"]
        index=prior["pages"]+1
    else:
        previous=None
        index=1
    passports=[]
    content={}
    total=0
    for entry in entries:
        if not isinstance(entry,dict) or set(entry)!={"passport","content"}:
            raise ValueError("invalid entry")
        p=entry["passport"]
        obj=entry["content"]
        check_passport(p,previous)
        h=p["content_sha256"]
        if h not in content:
            size=len(c.canonical(obj))
            total+=size
            if size>MAX_CONTENT_BYTES or total>MAX_CONTENT_BYTES:
                raise ValueError("page input content budget")
            c.restore_content(obj,h)
            content[h]=obj
        elif c.canonical(content[h])!=c.canonical(obj):
            raise ValueError("conflicting content")
        passports.append(p)
        previous=p
    body={"schema":PAGE,"index":index,"previous_page_sha256":expected_previous,"passports":passports}
    digest=c.pin(PAGE,body)
    if len(c.canonical(body))>MAX_PAGE_BYTES:
        raise ValueError("page byte budget")
    for h,obj in content.items():
        publish_object(root,"content",h,obj)
    publish_object(root,"pages",digest,body)
    return {"tail_page_sha256":digest,"page_index":index,
            "passports_in_page":len(passports),"distinct_content_in_page":len(content),
            "tip":previous,"stored_on_chain":False,"active_knowledge":False}


def import_v1(root,history,expected):
    c.verify_history(history,expected)
    return append(root,history)
