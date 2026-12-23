"""Local native preflight and offline upgrade review; never starts or migrates a node."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shlex
import stat
import subprocess as sp
import tempfile

from block_evidence import digest, require, ROOT
from upgrade_manifest_lab import binary_hash

CHAIN=Path(__file__).resolve().parents[1]
PIN=re.compile(r"[a-f0-9]{64}")
NETWORK=re.compile(r"inpinity-local-[a-f0-9]{24}")
IDENTITY_FIELDS={"Schema","Network","GenesisSHA256","AppStateSHA256","BinarySHA256","ValidatorAddress","NodeID"}

def regular(path):
    require(stat.S_ISREG(path.lstat().st_mode),"regular non-symlink file required: "+str(path))

def private_dir(path,create=False):
    if create:
        try:path.mkdir(mode=0o700)
        except FileExistsError:pass
    info=path.lstat()
    require(stat.S_ISDIR(info.st_mode) and info.st_uid==os.getuid() and stat.S_IMODE(info.st_mode)==0o700,
            "private directory required: "+str(path))
    return path

def unique(pairs):
    out={}
    for key,value in pairs:
        require(key not in out,"duplicate identity field")
        out[key]=value
    return out

def read(path,limit):
    regular(path)
    with path.open("rb") as f:raw=f.read(limit+1)
    require(0<len(raw)<=limit,"file size")
    return raw

def home_paths(user):
    return user/".inpinity-native-local-v1",user/".inpinity-native-tools"

def check_identity(home,expected=None):
    private_dir(home)
    doc=json.loads(read(home/"identity.json",8192),object_pairs_hook=unique)
    require(set(doc)==IDENTITY_FIELDS and doc["Schema"]=="inpinity.local-native-home.v1"
            and NETWORK.fullmatch(doc["Network"]),"local native identity")
    for key in ("GenesisSHA256","AppStateSHA256","BinarySHA256"):
        require(PIN.fullmatch(doc[key]),"invalid identity digest")
    for key in ("NodeID","ValidatorAddress"):
        require(re.fullmatch(r"[a-f0-9]{40}",doc[key]),"invalid public identity")
    if expected is not None:require(PIN.fullmatch(expected) and doc["GenesisSHA256"]==expected,"Genesis pin mismatch")
    config=home/"config"
    require(stat.S_ISDIR(config.lstat().st_mode),"native config directory")
    raw=read(config/"genesis.json",64*1024*1024)
    require(hashlib.sha256(raw).hexdigest()==doc["GenesisSHA256"],"Genesis bytes changed")
    genesis=json.loads(raw,object_pairs_hook=unique)
    require(genesis["chain_id"]==doc["Network"],"Genesis chain mismatch")
    return doc

def installed(tools,sha):
    require(PIN.fullmatch(sha),"binary pin")
    path=tools/("nativenode-"+sha)
    regular(path)
    require(binary_hash(path)[0]==sha and os.access(path,os.X_OK),"pinned executable missing or changed")
    return path

def git(*args):
    return sp.check_output(["git",*args],cwd=CHAIN,text=True).strip()

def checked_revision():
    require(git("branch","--show-current")=="main","main required")
    require(not git("status","--porcelain"),"working tree must be clean")
    revision=git("rev-parse","HEAD")
    require(revision==git("rev-parse","origin/main"),"fetch and synchronize main first")
    return revision

def prepare(user):
    home,tools=home_paths(user)
    if os.path.lexists(home):
        doc=check_identity(home)
        path=installed(private_dir(tools),doc["BinarySHA256"])
        return {"mode":"existing_home","binary":str(path),"genesis_pin":doc["GenesisSHA256"],
                "network":doc["Network"],"build_performed":False,"node_started":False,
                "start_command":shlex.join([str(path),"start","--genesis-pin",doc["GenesisSHA256"]])}
    revision=checked_revision()
    private_dir(tools,create=True)
    with tempfile.TemporaryDirectory(prefix="native-build-",dir=tools) as tmp:
        target=Path(tmp)/"nativenode"
        sp.run(["go","build","-mod=readonly","-o",str(target),"./cmd/nativenode"],cwd=CHAIN,check=True)
        require(checked_revision()==revision,"checkout changed during build")
        sha,_=binary_hash(target)
        path=tools/("nativenode-"+sha)
        target.chmod(0o700)
        try:os.link(target,path)
        except FileExistsError:pass
        installed(tools,sha)
    return {"mode":"fresh_home","revision":revision,"binary":str(path),"binary_sha256":sha,
            "build_performed":True,"node_started":False,
            "init_command":"cd "+shlex.quote(str(CHAIN))+" && "+shlex.join([str(path),"init"])}

def review(user,expected,candidate,candidate_pin):
    """Bytes-only review of a proposed successor, no execution or file replacement."""
    home,tools=home_paths(user)
    doc=check_identity(home,expected)
    current=installed(private_dir(tools),doc["BinarySHA256"])
    regular(candidate)
    sha,size=binary_hash(candidate)
    require(PIN.fullmatch(candidate_pin) and sha==candidate_pin,"candidate binary pin mismatch")
    require(sha!=doc["BinarySHA256"] and not candidate.samefile(current),"candidate must differ")
    body={"schema":"inpinity.local-native-upgrade-review.v1","network":doc["Network"],
          "genesis_root":ROOT,"genesis_sha256":expected,"identity_sha256":digest(doc),
          "source_binary_sha256":doc["BinarySHA256"],"target_binary_sha256":sha,"target_binary_bytes":size,
          "required":["signed checkpoint and stopped-state backup without exporting signer secrets",
                      "verified source and target revisions and exact binaries",
                      "separate disposable replay, migration and restart evidence",
                      "reviewed activation height and signing-state continuity",
                      "explicit approval; no blind rollback of signed history"],
          "candidate_executed":False,"identity_changed":False,"upgrade_authorized":False}
    return {"body":body,"report_sha256":digest(body)}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    sub=p.add_subparsers(dest="action",required=True)
    sub.add_parser("prepare")
    r=sub.add_parser("review-upgrade")
    r.add_argument("--genesis-pin",required=True)
    r.add_argument("--candidate",type=Path,required=True)
    r.add_argument("--candidate-pin",required=True)
    a=p.parse_args()
    user=Path.home().resolve()
    result=prepare(user) if a.action=="prepare" else review(user,a.genesis_pin,a.candidate,a.candidate_pin)
    print(json.dumps(result,indent=2,sort_keys=True))

if __name__=="__main__":main()
