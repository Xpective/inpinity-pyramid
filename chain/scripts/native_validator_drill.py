"""Four real persistent local validator processes in a fresh temporary HOME."""
import argparse,hashlib,json,os,signal,subprocess as sp,sys,tempfile,time
from native_validator_namespaces import network
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"explorer"))
import native_validator_monitor as monitor
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
import native_genesis_candidate as candidate
import testnet_operator_review as operator
import testnet_recovery_checkpoint as recovery
from block_evidence import digest
import testnet_private_topology as topology
import testnet_peer_evidence as peer_evidence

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
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary");parser.add_argument("builder");parser.add_argument("verifier")
    parser.add_argument("--private-namespaces",action="store_true")
    args=parser.parse_args()
    binary,builder,verifier=[str(Path(x).resolve()) for x in (args.binary,args.builder,args.verifier)]
    with network(args.private_namespaces) as net, tempfile.TemporaryDirectory(prefix="native-validator-ci-") as tmp:
        root=Path(tmp);env=dict(os.environ,HOME=tmp);processes=[];logs=[];pidfiles=[]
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
        genesis=root/"genesis.json";genesis.write_bytes(sp.check_output([builder],input=json.dumps(spec).encode(),cwd=Path(__file__).resolve().parents[1],timeout=60))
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
        hosts=[];acks=[];plan_pin=rp;extra=[]
        if net is not None:
            hosts=[{"validator_address":i["ValidatorAddress"].upper(),"private_ipv4":net.address(i["Slot"]),"p2p_port":27660} for i in ids]
            plan=topology.build(manifest,mp,rows,op,attestations,hosts);plan_pin=plan["plan_sha256"]
            for node in plan["body"]["nodes"]:
                st=topology.statement(plan,node)
                acks.append({"statement":st,"signature":keys[node["validator_address"]].sign(topology.DOMAIN+operator.canonical(st)).hex()})
            pf=root/"private-plan.json";af=root/"private-acks.json"
            pf.write_bytes(operator.canonical(plan));af.write_bytes(operator.canonical(acks))
            extra=[pf,plan_pin,af]
            run("protect-private",1,gp,rp,mp,op,rows[0]["review_key"],pf,"0"*64,af,ok=False)
        policies={i["Slot"]:json.loads(run("protect-private" if net else "protect",i["Slot"],gp,rp,mp,op,
            next(x["review_key"] for x in rows if x["validator_address"]==i["ValidatorAddress"].upper()),*extra))["policy_sha256"] for i in ids}
        if net is not None:
            # Outside its namespace the private listen address is absent.
            run("first-start",1,gp,rp,policies[1],ok=False)
            assert not (root/".inpinity-native-validator-v1-1/started.json").exists()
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
                pidfile=root/("pid-%d-%d"%(int(first),i))
                cmd=[binary,*args] if net is None else net.command(i,[binary,*args],pidfile,root)
                processes.append(sp.Popen(cmd,env=env,stdout=log,stderr=log))
                pidfiles.append(pidfile if net is not None else None)
        def stop(strict=False):
            for p,pf in zip(processes,pidfiles):
                if p.poll() is None:
                    if pf is None:p.send_signal(signal.SIGTERM)
                    elif pf.exists():
                        try:os.kill(int(pf.read_text()),signal.SIGTERM)
                        except ProcessLookupError:pass
                    else:p.terminate()
            for p,pf in zip(processes,pidfiles):
                try:p.wait(timeout=20)
                except sp.TimeoutExpired:
                    if pf is not None and pf.exists():
                        try:os.kill(int(pf.read_text()),signal.SIGKILL)
                        except ProcessLookupError:pass
                    p.kill();p.wait()
            codes=[p.returncode for p in processes];processes.clear();pidfiles.clear()
            if strict:assert all(c==0 for c in codes),codes
        def wait(min_height):
            deadline=time.monotonic()+80
            while time.monotonic()<deadline:
                assert all(p.poll() is None for p in processes),"validator exited"
                obs=monitor.inspect(root)
                if obs["checkpoint_agreement"]=="four_peer_reported_match" and min(n["checkpoint"]["height"] for n in obs["nodes"])>=min_height:
                    # Actual Comet SecretConnection peer IDs, not TCP probes.
                    snapshots=[json.loads((root/(".inpinity-native-validator-v1-%d"%i["Slot"])/"observation.json").read_bytes()) for i in ids]
                    if all(v["PeerPolicySHA256"]==plan_pin and v["PrivateTopology"]==(net is not None) and
                           len(v["AuthenticatedPeers"])==3 and
                           {p["NodeID"]:p["RemoteIP"] for p in v["AuthenticatedPeers"] if p["IdentityAndAddressMatch"]}==
                           {i["NodeID"]:(net.address(i["Slot"]) if net else "127.0.0.1") for i in ids if i["Slot"]!=v["Slot"]} for v in snapshots):
                        points=[v.get("Point") for v in snapshots]
                        if all(p is not None for p in points) and len({(p["Height"],p["AppHash"],p["BlockHash"],p["FollowingBlockHash"]) for p in points})==1 and points[0]["Height"]>=min_height:
                            return obs,snapshots
                time.sleep(.2)
            raise RuntimeError("common checkpoint unavailable: "+json.dumps(monitor.inspect(root)))
        try:
            start(first=True);a,before_snapshots=wait(2);run("first-start",1,gp,rp,policies[1],ok=False)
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
            start();b,after_snapshots=wait(h+2);verify_proofs(b)
            fixed=monitor.FixedSetVerifier(verifier,sha(Path(verifier)),gp)
            verified=monitor.inspect(root,verifier=fixed)
            assert verified["verified_checkpoint_count"]==4,verified
            assert all(x["node_id"]==y["node_id"] and x["validator_address"]==y["validator_address"] for x,y in zip(a["nodes"],b["nodes"]))
            signed=None
            if net is not None:
                challenge=hashlib.sha256(os.urandom(32)).hexdigest()
                verify=lambda proof:recovery.verify_proof(genesis,proof,mb,Path(verifier),vp)
                statements=peer_evidence.build(manifest,mp,rows,op,attestations,hosts,plan_pin,acks,challenge,after_snapshots,verify)
                sigs=[{"statement":s,"signature":keys[s["validator_address"]].sign(peer_evidence.DOMAIN+operator.canonical(s)).hex()} for s in statements]
                signed=peer_evidence.signed_review(statements,rows,sigs)
                assert signed["body"]["reported_authenticated_peer_links"]==12
            stop(strict=True)
            result={"schema":"inpinity.local-validator-restart.study.v1","before":a,"after":b,"private_network_namespaces":net is not None,
                    "private_peer_evidence":signed,"independent_physical_hosts":False,"production_authorized":False}
            output=os.getenv("INPINITY_VALIDATOR_DRILL_REPORT")
            if output:
                with open(output,"x") as f:json.dump(result,f,sort_keys=True)
            print(json.dumps(result))
        except BaseException:
            for log in logs:
                log.seek(0);print(log.read().decode(errors="replace")[-8000:],file=sys.stderr)
            raise
        finally:
            stop()
            for log in logs:log.close()
if __name__=="__main__":main()
