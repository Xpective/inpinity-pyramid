"""Four real persistent local validator processes in a fresh temporary HOME."""
import hashlib,json,os,signal,subprocess as sp,sys,tempfile,time
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"explorer"))
import native_validator_monitor as monitor
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
import native_genesis_candidate as candidate
import testnet_operator_review as operator
import testnet_recovery_checkpoint as recovery
from block_evidence import digest

def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def address(i):
    # 20 deterministic synthetic public address bytes, Bech32 checksum.
    chars="qpzry9x8gf2tvdw0s3jn54khce6mua7l";hrp="inpi"
    data=[(int.from_bytes(bytes([i])*20,"big")>>shift)&31 for shift in range(155,-1,-5)]
    check=1
    for v in [ord(c)>>5 for c in hrp]+[0]+[ord(c)&31 for c in hrp]+data+[0]*6:
        top=check>>25;check=((check&0x1ffffff)<<5)^v
        for bit,g in enumerate((0x3b6a57b2,0x26508e6d,0x1ea119fa,0x3d4233dd,0x2a1462b3)):
            if (top>>bit)&1:check^=g
    check^=1
    return hrp+"1"+"".join(chars[x] for x in data+[(check>>shift)&31 for shift in range(25,-1,-5)])
def main():
    binary,builder,verifier=[str(Path(x).resolve()) for x in sys.argv[1:]]
    with tempfile.TemporaryDirectory(prefix="native-validator-ci-") as tmp:
        root=Path(tmp);env=dict(os.environ,HOME=tmp);processes=[];logs=[]
        def run(*a,ok=True):
            p=sp.run([binary,*map(str,a)],env=env,capture_output=True,timeout=60)
            assert (p.returncode==0)==ok,(p.stdout,p.stderr)
            return p.stdout
        ids=[json.loads(run("init",i)) for i in range(1,5)]
        run("init",1,ok=False)
        roster=root/"roster.json";roster.write_text(json.dumps(ids))
        spec={"network":"inpinity-testnet-review-"+hashlib.sha256(tmp.encode()).hexdigest()[:12],
              "genesis_time":time.strftime("%Y-%m-%dT%H:%M:%SZ",time.gmtime()),
              "validators":[{"consensus_key_hex":i["ConsensusKey"],"account":address(i["Slot"])} for i in ids]}
        genesis=root/"genesis.json";genesis.write_bytes(sp.check_output([builder],input=json.dumps(spec).encode(),timeout=60))
        gp,rp=sha(genesis),sha(roster)
        run("bind",1,genesis,roster,"0"*64,rp,ok=False)
        for i in range(1,5):run("bind",i,genesis,roster,gp,rp)
        run("bind",1,genesis,roster,gp,rp,ok=False)
        run("start",1,"0"*64,rp,ok=False)
        # Separate review keys are held by the disposable coordinator,
        # never installed inside the signing homes.
        manifest=candidate.inspect(genesis,Path(binary),sp.check_output(["git","rev-parse","HEAD"],text=True).strip())
        mp=manifest["manifest_sha256"];mb=manifest["body"]
        keys={};rows=[]
        for i in ids:
            key=Ed25519PrivateKey.generate();pub=key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw).hex()
            addr=i["ValidatorAddress"].upper();keys[addr]=key
            rows.append({"validator_address":addr,"node_id":i["NodeID"],"review_key":pub,"operator_label":"op-"+str(i["Slot"]),"failure_domain":"fd-"+str(i["Slot"])})
        reg=operator.roster(manifest,mp,rows);op=digest(reg)
        attestations=[]
        for row in reg["operators"]:
            st=operator.statement(reg,row);attestations.append({"statement":st,"signature":keys[row["validator_address"]].sign(operator.DOMAIN+operator.canonical(st)).hex()})
        policies={i["Slot"]:json.loads(run("protect",i["Slot"],gp,rp,mp,op, next(x["review_key"] for x in rows if x["validator_address"]==i["ValidatorAddress"].upper())))["policy_sha256"] for i in ids}
        receipts={}
        initial=[json.loads(run("audit",i,gp,rp)) for i in range(1,5)]
        assert all(w["Height"]==0 for w in initial)
        signer=root/".inpinity-native-validator-v1-1/data/priv_validator_state.json"
        initial_signer=signer.read_bytes()
        def verify_proofs(obs):
            for row in obs["nodes"]:
                path=root/(".inpinity-native-validator-v1-%d"%row["slot"])/"observation.json"
                value=json.loads(path.read_bytes())
                # Independently verify the exact snapshot read now; it
                # may have advanced since the monitor's previous read.
                proof=value["Proof"];point=value["Point"]
                if proof is None or point is None:raise AssertionError("proof unavailable")
                result=json.loads(sp.check_output([verifier,"--native-four",str(genesis),gp],input=json.dumps(proof).encode(),timeout=20))
                assert result["Schema"]=="inpinity.four-native-verified.v1" and result["Height"]==point["Height"] and result["AppHash"]==point["AppHash"]
                assert result["MembershipsVerified"]==3 and not result["ProductionAuthorized"]
                bad=dict(proof,GenesisSHA256="0"*64)
                p=sp.run([verifier,"--native-four",str(genesis),gp],input=json.dumps(bad).encode(),capture_output=True,timeout=20)
                assert p.returncode!=0
        def start(first=False):
            for i in range(1,5):
                log=tempfile.TemporaryFile();logs.append(log)
                args=["first-start" if first else "start",str(i),gp,rp,policies[i]]
                if not first:args+=list(map(str,receipts[i]))
                processes.append(sp.Popen([binary,*args],env=env,stdout=log,stderr=log))
        def stop(strict=False):
            for p in processes:
                if p.poll() is None:p.send_signal(signal.SIGTERM)
            for p in processes:
                try:p.wait(timeout=20)
                except sp.TimeoutExpired:p.kill();p.wait()
            codes=[p.returncode for p in processes];processes.clear()
            if strict:assert all(c==0 for c in codes),codes
        def wait(min_height):
            deadline=time.monotonic()+80
            while time.monotonic()<deadline:
                assert all(p.poll() is None for p in processes),"validator exited"
                obs=monitor.inspect(root)
                if obs["checkpoint_agreement"]=="four_peer_reported_match" and min(n["checkpoint"]["height"] for n in obs["nodes"])>=min_height:
                    # Actual Comet SecretConnection peer IDs, not TCP probes.
                    snapshots=[json.loads((root/(".inpinity-native-validator-v1-%d"%i["Slot"])/"observation.json").read_bytes()) for i in ids]
                    if all(v["PeerPolicySHA256"]==rp and not v["PrivateTopology"] and
                           {p["NodeID"] for p in v["AuthenticatedPeers"] if p["IdentityAndAddressMatch"] and p["RemoteIP"]=="127.0.0.1"}==
                           {i["NodeID"] for i in ids if i["Slot"]!=v["Slot"]} for v in snapshots):
                        return obs
                time.sleep(.2)
            raise RuntimeError("common checkpoint unavailable: "+json.dumps(monitor.inspect(root)))
        try:
            start(first=True);a=wait(2);run("first-start",1,gp,rp,policies[1],ok=False)
            verify_proofs(a);run("audit",1,gp,rp,ok=False)
            h=a["nodes"][0]["checkpoint"]["height"]
            stop(strict=True)
            assert monitor.inspect(root)["fresh_observations"]==0
            floors=[json.loads(run("audit",i,gp,rp)) for i in range(1,5)]
            assert all(w["Height"]>0 for w in floors)
            vp=sha(Path(verifier))
            for i,w in enumerate(floors,1):
                value=json.loads((root/(".inpinity-native-validator-v1-%d"%i)/"observation.json").read_bytes())
                proof=value["Proof"];v=recovery.verify_proof(genesis,proof,mb,Path(verifier),vp)
                addr=ids[i-1]["ValidatorAddress"].upper()
                st=recovery.statement(manifest,mp,rows,op,attestations,addr,w,v,digest(proof),vp)
                rec={"statement":st,"signature":keys[addr].sign(recovery.DOMAIN+operator.canonical(st)).hex()}
                path=root/("external-receipt-%d.json"%i);path.write_bytes(operator.canonical(rec));receipts[i]=(path,digest(rec))
            run("first-start",1,gp,rp,policies[1],ok=False)
            run("start",1,gp,rp,policies[1],receipts[1][0],"0"*64,ok=False)
            run("start",1,gp,rp,"0"*64,*receipts[1],ok=False)
            # Disposable CI fixture only: inject a stale signer state
            # while stopped; must reject BEFORE constructing consensus.
            current=signer.read_bytes()
            try:
                signer.write_bytes(initial_signer)
                run("audit",1,gp,rp,ok=False);run("start",1,gp,rp,policies[1],*receipts[1],ok=False)
            finally:signer.write_bytes(current)
            start();b=wait(h+2);verify_proofs(b)
            fixed=monitor.FixedSetVerifier(verifier,sha(Path(verifier)),gp)
            verified=monitor.inspect(root,verifier=fixed)
            assert verified["verified_checkpoint_count"]==4,verified
            assert all(x["node_id"]==y["node_id"] and x["validator_address"]==y["validator_address"] for x,y in zip(a["nodes"],b["nodes"]))
            print(json.dumps({"schema":"inpinity.local-validator-restart.study.v1","before":a,"after":b,"production_authorized":False}))
        except BaseException:
            for log in logs:
                log.seek(0);print(log.read().decode(errors="replace")[-8000:],file=sys.stderr)
            raise
        finally:
            stop()
            for log in logs:log.close()
if __name__=="__main__":main()
