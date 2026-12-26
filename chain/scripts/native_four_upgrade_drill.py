"""Private four-process source/successor owner-history upgrade review."""
import hashlib
import json
import os
from pathlib import Path
import subprocess as sp
import tempfile

def sha(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()

def main():
    with tempfile.TemporaryDirectory(prefix="inpinity-four-upgrade-build-") as raw:
        directory=Path(raw).resolve()
        source,successor=directory/"source",directory/"successor"
        for binary,tags in ((source,"native_network_review,native_upgrade_review"),
                            (successor,"native_network_review,native_upgrade_review,native_upgrade_successor")):
            sp.run(["go","test","-mod=readonly","-c","-tags="+tags,"-o",str(binary),"./app"],check=True,timeout=240)
        before,after=sha(source),sha(successor)
        assert before!=after
        report=directory/"report.json"
        env=dict(os.environ,INPINITY_FOUR_UPGRADE_SUCCESSOR=str(successor),INPINITY_NATIVE_REVIEW_REPORT=str(report))
        sp.run([str(source),"-test.run=^TestRegularNativeFourProcessNetwork$","-test.v","-test.timeout=350s"],env=env,check=True,timeout=360)
        result=json.loads(report.read_text())
        assert result["source_binary_sha256"]==before and result["successor_binary_sha256"]==after
        assert sha(source)==before and sha(successor)==after
        assert result["owner_archive_upgrade_height"]==30
        assert result["owner_archive_verified_all_phases"]
        phases=[result["before"],result["outage_start"],result["after"]]
        for i,phase in enumerate(phases):
            assert len(phase)==4 and len({r["PID"] for r in phase})==4
            assert all(r["OwnerHistory"]==phases[0][0]["OwnerHistory"] for r in phase)
            assert all(r["UpgradeVersion"]==(1 if i==0 else 2) for r in phase)
            assert all(r.get("UpgradeDoneHeight",0)==(0 if i==0 else 30) for r in phase)
            assert all(r["BinarySHA"]==(before if i==0 else after) for r in phase)
        assert result["three_validator_progress_blocks"]>0
        assert result["two_validator_halt_height"]>0
        assert not result["production_authorized"]
        encoded=json.dumps(result,sort_keys=True)
        output=os.environ.get("INPINITY_FOUR_UPGRADE_REPORT")
        if output:
            with open(output,"x",encoding="utf-8") as f:
                f.write(encoded+"\n")
        print(encoded)

if __name__=="__main__":
    main()
