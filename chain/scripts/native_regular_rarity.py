"""Compile the native Rarity review from committed sources, without Go overlays."""
import hashlib
import os
from native_flow_performance import compare, publish
import json
from pathlib import Path
import subprocess as sp
import sys
import tempfile
import tarfile

ROOT=Path(__file__).resolve().parents[2]


def run():
    with tempfile.TemporaryDirectory(prefix="inpinity-native-regular-") as tmp:
        folder=Path(tmp)
        # Only tracked committed sources, no user DBs, keys or ignored files.
        archive=folder/"source.tar"
        with archive.open("xb") as out:
            sp.run(["git","archive","HEAD","chain","artifacts/genesis"],cwd=ROOT,stdout=out,check=True)
        with tarfile.open(archive) as tar:
            tar.extractall(folder,filter="data")
        chain=folder/"chain"
        sp.run([sys.executable,"-B","-m","unittest","discover","-s","scripts",
                "-p","test_native_flow_performance.py","-v"],cwd=chain,check=True,timeout=30)
        generated=folder/"generated"
        sp.run(["go","run","github.com/bufbuild/buf/cmd/buf@v1.50.0","generate","proto",
                "--template","proto/buf.gen.gogo.yaml","--path","proto/inpinity/monetary/v1/tx.proto",
                "--output",str(generated)],cwd=chain,check=True,timeout=240)
        source=generated/"inpinity/monetary/v1/tx.pb.go"
        target=chain/"x/monetary/msgserver/tx.pb.go"
        raw=source.read_bytes()
        if target.exists() and target.read_bytes()!=raw:
            raise ValueError("committed binding differs from pinned generator")
        if not target.exists():
            target.write_bytes(raw)
        binary=folder/"nativeprofile"
        sp.run(["go","build","-mod=readonly","-buildvcs=false","-tags=rarity_service","-o",str(binary),
                "./cmd/nativeprofile"],cwd=chain,check=True,timeout=240)
        first=json.loads(sp.check_output([binary],cwd=chain,timeout=60))
        second=json.loads(sp.check_output([binary],cwd=chain,timeout=60))
        if first!=second or first["profile"]["rarity_messages_enabled"] or first["profile"]["live_startup_enabled"]:
            raise ValueError("native inspection identity drift or unexpected activation")
        result=sp.run(["go","test","-mod=readonly","-tags=rarity_service","-count=1","-v",
                "-benchtime=100ms","-run","^TestRegularNativeRarityService$","./app"],cwd=chain,text=True,stdout=sp.PIPE,stderr=sp.STDOUT,timeout=300)
        print(result.stdout,flush=True)
        result.check_returncode()
        revision=sp.check_output(["git","rev-parse","HEAD"],cwd=ROOT,text=True).strip()
        publish(compare(result.stdout,revision),os.environ.get("GITHUB_STEP_SUMMARY"))
        with binary.open("rb") as f: binary_pin=hashlib.file_digest(f,"sha256").hexdigest()
        print(json.dumps({"schema":"inpinity.regular-native-rarity-review.v1",
             "source_revision":sp.check_output(["git","rev-parse","HEAD"],cwd=ROOT,text=True).strip(),
             "generated_sha256":hashlib.sha256(raw).hexdigest(),"binary_sha256":binary_pin,
             "inspection":first,"go_overlay_used":False,"public_daemon_started":False,
             "production_authorized":False},sort_keys=True),flush=True)


if __name__=="__main__":
    run()
