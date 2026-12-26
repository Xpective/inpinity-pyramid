"""Two regular tagged binaries, one disposable CometBFT history. No overlays."""
import hashlib
import json
import os
from pathlib import Path
import subprocess as sp
import tempfile

def sha(path):
    with path.open("rb") as f:return hashlib.file_digest(f,"sha256").hexdigest()

def main():
    with tempfile.TemporaryDirectory(prefix="inpinity-native-upgrade-build-") as build, tempfile.TemporaryDirectory(prefix="inpinity-native-upgrade-review-") as home:
        build=Path(build);home=Path(home).resolve()
        source=build/"source";successor=build/"successor"
        for binary,tags in ((source,"native_upgrade_review"),(successor,"native_upgrade_review,native_upgrade_successor")):
            sp.run(["go","test","-mod=readonly","-c","-tags="+tags,"-o",str(binary),"./app"],check=True,timeout=240)
        source_pin,target_pin=sha(source),sha(successor)
        assert source_pin!=target_pin
        reports=[]
        for phase,binary,pin in (("source",source,source_pin),("successor",successor,target_pin),("reopen",successor,target_pin)):
            env=dict(os.environ,INPINITY_NATIVE_UPGRADE_PHASE=phase,INPINITY_NATIVE_UPGRADE_HOME=str(home))
            sp.run([str(binary),"-test.run=^TestRegularNativeDaemonUpgradeBoundary$","-test.v","-test.timeout=110s"],env=env,check=True,timeout=120)
            report=json.loads((home/(phase+".json")).read_text())
            assert report["BinarySHA256"]==pin and sha(binary)==pin
            reports.append(report)
        a,b,c=reports
        assert len({r["PID"] for r in reports})==3
        assert len({r["GenesisPin"] for r in reports})==1
        assert len({r["ValidatorAddress"] for r in reports})==1
        assert a["Height"]==5 and a["DoneHeight"]==0 and b["DoneHeight"]==c["DoneHeight"]==6
        assert a["Height"]<b["Height"]<c["Height"]
        assert a["OwnerHistory"]==b["OwnerHistory"]==c["OwnerHistory"]
        assert a["OwnerHistory"]["First"]["Count"]==2
        assert a["OwnerHistory"]["Latest"]["Count"]==4
        assert all(r["OwnerHistoryProofHeight"]==r["Point"]["Height"] for r in reports)
        report=json.dumps({"schema":"inpinity.regular-native-upgrade-review.v1","source_binary_sha256":source_pin,
            "successor_binary_sha256":target_pin,"reports":reports,"go_overlay_used":False,
            "actual_cometbft":True,"controlled_source_stop":True,"automatic_upgrade_authorized":False,
            "independent_operators_authenticated":False,"production_authorized":False},sort_keys=True)
        output=os.environ.get("INPINITY_NATIVE_UPGRADE_REPORT")
        if output:
            with open(output,"x",encoding="utf-8") as f:f.write(report+"\n")
        print(report)
if __name__=="__main__":main()
