"""Private, streaming age transport for an already verified coordinated Genome.

age is an external, operator-installed cryptographic implementation.
No custom cipher, password, key generation, key escrow or network access.
The inner framing is only a bounded file inventory, not encryption.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import tempfile

from knowledge import (active_snapshot as local, coordinated_genome as coordinated,
                       dictionary_snapshot as dictionary, unified_genome as unified,
                       continuity as c)

SCHEMA="inpinity.private-genome.age-payload.v1"
MAGIC=b"INPINITY-GENOME-AGE-V1\n"
MAX_HEADER=128*1024
MAX_FILES=72
MAX_TOTAL=34*1024**3
MAX_CIPHER=MAX_TOTAL+64*1024**2
CHUNK=1024**2
FIXED={"manifest.json","capture-receipt.json","lessons.json","memory.json",
       "visual.json","models.json","dictionary/manifest.json"}
OBJECT=re.compile(r"dictionary/sources/[0-9a-f]{64}\.jsonl(?:\.gz)?\Z")
RECIPIENT=re.compile(r"age1[023456789acdefghjklmnpqrstuvwxyz]{58}\Z")
IDENTITY=re.compile(r"AGE-SECRET-KEY-1[023456789ACDEFGHJKLMNPQRSTUVWXYZ]{58}\Z")


def require(ok,message):
    if not ok:
        raise ValueError(message)


def executable():
    path=shutil.which("age")
    require(path is not None,"install the official age executable first")
    return path


def file_limit(name):
    if name in ("manifest.json","capture-receipt.json"):
        return unified.MAX_MANIFEST
    if name=="dictionary/manifest.json":
        return dictionary.MAX_MANIFEST
    if name in FIXED:
        return local.MAX_BYTES
    require(isinstance(name,str) and OBJECT.fullmatch(name),"unexpected package file")
    return dictionary.MAX_SOURCE_BYTES


def regular(path):
    require(path.is_file() and not path.is_symlink(),"existing regular non-symlink file required")
    require(stat.S_ISREG(path.stat().st_mode),"regular file required")


def digest(path,limit):
    regular(path)
    h=hashlib.sha256();size=0
    with path.open("rb") as f:
        for chunk in iter(lambda:f.read(CHUNK),b""):
            size+=len(chunk);require(size<=limit,"file byte budget")
            h.update(chunk)
    require(size>0,"empty file")
    return size,h.hexdigest()


def inventory(root):
    root=unified.root_path(root)
    require({p.name for p in root.iterdir()}=={n for n in FIXED if "/" not in n}|{"dictionary"},
            "unexpected top-level package contents")
    folder=root/"dictionary"
    require(folder.is_dir() and not folder.is_symlink() and
            {p.name for p in folder.iterdir()}=={"manifest.json","sources"},"dictionary layout")
    sources=folder/"sources"
    require(sources.is_dir() and not sources.is_symlink(),"dictionary source directory")
    names=sorted(FIXED|{"dictionary/sources/"+p.name for p in sources.iterdir()})
    require(len(FIXED)<len(names)<=MAX_FILES,"package file count")
    rows=[];total=0
    for name in names:
        size,pin=digest(root/name,file_limit(name))
        total+=size;require(total<=MAX_TOTAL,"aggregate plaintext budget")
        rows.append({"name":name,"bytes":size,"sha256":pin})
    return rows


def header(rows,capture_pin,manifest_pin):
    require(c.hash_ok(capture_pin) and c.hash_ok(manifest_pin),"detached private pins required")
    return {"schema":SCHEMA,"capture_sha256":capture_pin,"manifest_sha256":manifest_pin,"files":rows}


def check_header(body,capture_pin,manifest_pin):
    require(isinstance(body,dict) and set(body)=={"schema","capture_sha256","manifest_sha256","files"}
            and body["schema"]==SCHEMA and body["capture_sha256"]==capture_pin
            and body["manifest_sha256"]==manifest_pin and c.hash_ok(capture_pin) and c.hash_ok(manifest_pin),
            "inner package identity")
    rows=body["files"]
    require(isinstance(rows,list) and len(FIXED)<len(rows)<=MAX_FILES,"package file count")
    names=[];total=0
    for r in rows:
        require(isinstance(r,dict) and set(r)=={"name","bytes","sha256"} and isinstance(r["name"],str),
                "file inventory row")
        limit=file_limit(r["name"])
        require(type(r["bytes"]) is int and 0<r["bytes"]<=limit and c.hash_ok(r["sha256"]),"file inventory bounds")
        names.append(r["name"]);total+=r["bytes"]
        require(total<=MAX_TOTAL,"aggregate plaintext budget")
    require(names==sorted(set(names)) and FIXED<=set(names),"file inventory coverage or order")
    return rows


def emit(stream,root,body):
    raw=c.canonical(body)
    require(0<len(raw)<=MAX_HEADER,"header budget")
    stream.write(MAGIC);stream.write(len(raw).to_bytes(4,"big"));stream.write(raw)
    for r in body["files"]:
        path=root/r["name"];regular(path)
        h=hashlib.sha256();size=0
        with path.open("rb") as f:
            for chunk in iter(lambda:f.read(CHUNK),b""):
                size+=len(chunk);require(size<=r["bytes"],"source changed while sealing")
                h.update(chunk);stream.write(chunk)
        require(size==r["bytes"] and h.hexdigest()==r["sha256"],"source changed while sealing")


def exact(stream,size):
    data=stream.read(size)
    require(len(data)==size,"truncated inner payload")
    return data


def extract(stream,root,capture_pin,manifest_pin):
    require(exact(stream,len(MAGIC))==MAGIC,"unknown inner package format")
    size=int.from_bytes(exact(stream,4),"big")
    require(0<size<=MAX_HEADER,"header budget")
    raw=exact(stream,size);body=json.loads(raw,object_pairs_hook=local.unique)
    require(c.canonical(body)==raw,"noncanonical inner header")
    rows=check_header(body,capture_pin,manifest_pin)
    (root/"dictionary").mkdir(mode=0o700)
    (root/"dictionary/sources").mkdir(mode=0o700)
    for r in rows:
        path=root/r["name"];h=hashlib.sha256();remaining=r["bytes"]
        with os.fdopen(os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),"wb") as f:
            while remaining:
                chunk=exact(stream,min(CHUNK,remaining));remaining-=len(chunk)
                f.write(chunk);h.update(chunk)
        require(h.hexdigest()==r["sha256"],"inner file checksum mismatch")
    require(stream.read(1)==b"","trailing inner payload")


def recipients(values):
    require(isinstance(values,(list,tuple)) and 1<=len(values)<=8 and
            all(isinstance(s,str) and RECIPIENT.fullmatch(s) for s in values) and
            len(set(values))==len(values),"select one to eight distinct native age recipients")
    return values


def native_identity(path):
    path=Path(path);regular(path)
    require(path.stat().st_mode&0o077==0,"identity file must be private (chmod 600)")
    with path.open("rb") as f:raw=f.read(16385)
    require(0<len(raw)<=16384,"identity file budget")
    lines=[line.strip() for line in raw.decode("ascii").splitlines() if line.strip() and not line.startswith("#")]
    require(len(lines)==1 and IDENTITY.fullmatch(lines[0]),"one native age identity required")
    # Never print, return, archive or pass the secret text as an argument.
    return path.resolve()


def seal(root,capture_pin,manifest_pin,recipient_list,output):
    age=executable();root=unified.root_path(root);output=Path(output)
    require(not output.resolve().is_relative_to(root.resolve()),"encrypted output must be outside source")
    require(not output.exists() and not output.is_symlink(),"output already exists")
    values=recipients(recipient_list)
    rows=inventory(root)
    coordinated.verify(root,capture_pin,manifest_pin)
    body=header(rows,capture_pin,manifest_pin);check_header(body,capture_pin,manifest_pin)
    args=[age,"--encrypt"]
    for value in values:args.extend(("-r",value))
    # Ciphertext is written to a private same-directory temporary file.
    # No unencrypted tar file or duplicate plaintext package is created.
    with tempfile.NamedTemporaryFile(dir=output.parent) as tmp:
        with subprocess.Popen(args,stdin=subprocess.PIPE,stdout=tmp,stderr=subprocess.DEVNULL) as proc:
            try:
                with proc.stdin as stream:emit(stream,root,body)
                require(proc.wait()==0,"age encryption failed")
            except BaseException:
                if proc.poll() is None:proc.kill()
                proc.wait()
                raise
        tmp.flush();os.fsync(tmp.fileno())
        size,pin=digest(Path(tmp.name),MAX_CIPHER)
        os.link(tmp.name,output)
    sync_directory(output.parent)
    return {"schema":SCHEMA+".sealed","ciphertext_sha256":pin,"ciphertext_bytes":size,
            "file_count":len(rows),"recipient_count":len(values),"source_replay_verified":True,
            "encrypted":True,"decryption_tested":False,"stored_on_chain":False,"live_activation":False}


def sync_directory(path):
    fd=os.open(path,os.O_RDONLY)
    try:os.fsync(fd)
    finally:os.close(fd)


def open_vault(path,expected,capture_pin,manifest_pin,identity,destination=None):
    age=executable();path=Path(path);regular(path)
    require(c.hash_ok(expected),"detached ciphertext pin required")
    require(c.hash_ok(capture_pin) and c.hash_ok(manifest_pin),"detached private pins required")
    key=native_identity(identity)
    dest=Path(destination) if destination is not None else None
    if dest is not None:
        require(not dest.exists() and not dest.is_symlink(),"destination already exists")
    # Use one open encrypted file for the hash and decryption. As with
    # other local tools, concurrent malicious modifications are excluded.
    with path.open("rb") as ciphertext:
        h=hashlib.sha256();size=0
        for chunk in iter(lambda:ciphertext.read(CHUNK),b""):
            size+=len(chunk);require(size<=MAX_CIPHER,"ciphertext byte budget")
            h.update(chunk)
        require(size>0 and h.hexdigest()==expected,"ciphertext pin mismatch")
        ciphertext.seek(0)
        # Verification materializes private plaintext in a mode-0700
        # temporary directory. Prefer a trusted encrypted local volume.
        with tempfile.TemporaryDirectory(prefix=".inpinity-age-",dir=dest.parent if dest is not None else None) as tmp:
            root=Path(tmp)/"package";root.mkdir(mode=0o700)
            with subprocess.Popen([age,"--decrypt","-i",str(key)],stdin=ciphertext,
                                  stdout=subprocess.PIPE,stderr=subprocess.DEVNULL) as proc:
                try:
                    with proc.stdout as stream:extract(stream,root,capture_pin,manifest_pin)
                    # Require age's final authentication/EOF, not merely
                    # successfully decrypted prefix chunks.
                    require(proc.wait()==0,"age authentication failed")
                except BaseException:
                    if proc.poll() is None:proc.kill()
                    proc.wait()
                    raise
            checked=coordinated.verify(root,capture_pin,manifest_pin)
            if dest is not None:
                # Reserve the destination exclusively and move the fully
                # checked package on the same filesystem. No live paths.
                dest.mkdir(mode=0o700,parents=False,exist_ok=False)
                try:os.rename(root,dest)
                except BaseException:
                    dest.rmdir()
                    raise
                sync_directory(dest.parent)
            return {"schema":SCHEMA+".review","ciphertext_sha256":expected,"ciphertext_bytes":size,
                    "capture_sha256":capture_pin,"manifest_sha256":manifest_pin,
                    "components":checked["components"],"age_authenticated":True,
                    "component_replay_verified":True,"plaintext_package_restored":dest is not None,
                    "stored_on_chain":False,"full_ai_state":False,"live_activation":False}
