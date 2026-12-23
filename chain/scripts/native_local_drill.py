"""Run exact local native binary in a fresh temporary HOME, twice."""
import json,os,signal,subprocess as sp,sys,tempfile,time,urllib.request,urllib.error,shutil
from pathlib import Path
def main():
    binary=str(Path(sys.argv[1]).resolve())
    verifier=str(Path(sys.argv[2]).resolve())
    with tempfile.TemporaryDirectory(prefix="native-local-ci-") as home:
        env=dict(os.environ,HOME=home)
        def run(*args,ok=True):
            r=sp.run([binary,*args],env=env,capture_output=True,text=True,timeout=60)
            if (r.returncode==0)!=ok:raise RuntimeError(r.stdout+r.stderr)
            return r.stdout
        id=json.loads(run("init"));pin=id["GenesisSHA256"]
        run("init",ok=False);run("start","--genesis-pin","0"*64,ok=False)
        changed=Path(home)/"different-binary"
        shutil.copy2(binary,changed)
        with changed.open("ab") as f:f.write(b"changed")
        wrong=sp.run([str(changed),"start","--genesis-pin",pin],env=env,capture_output=True,text=True,timeout=20)
        assert wrong.returncode!=0 and "binary changed" in wrong.stderr,wrong.stderr
        genesis=Path(home)/".inpinity-native-local-v1/config/genesis.json"
        import native_genesis_candidate as candidate
        revision=sp.check_output(["git","rev-parse","HEAD"],text=True).strip()
        manifest=candidate.inspect(genesis,Path(binary),revision)
        assert manifest["body"]["genesis_sha256"]==pin and manifest["body"]["binary_sha256"]==id["BinarySHA256"]
        assert manifest["body"]["local_fixture_network"] and not manifest["body"]["mainnet_authorized"]
        accounts=None
        if len(sys.argv)>3:
            accounts=json.loads(sp.check_output([str(Path(sys.argv[3]).resolve()),str(genesis)],env=env,timeout=60))
            assert accounts["genesis_sha256"]==pin and accounts["supply_units"]==manifest["body"]["bank"]["supply"]["uinpi"]
            assert accounts["validators"]==1 and accounts["direct_bonded_profile"] and not accounts["production_authorized"]
            account_out=os.getenv("INPINITY_NATIVE_ACCOUNTS_REPORT")
            if account_out:
                with open(account_out,"x") as f:json.dump(accounts,f,sort_keys=True)
        output=os.getenv("INPINITY_NATIVE_CANDIDATE_REPORT")
        if output:
            with open(output,"x") as f:json.dump(manifest,f,sort_keys=True)
        def verify(bundle,expected=pin,ok=True):
            r=sp.run([verifier,"--native-local",str(genesis),expected],input=json.dumps(bundle),capture_output=True,text=True,timeout=10)
            if (r.returncode==0)!=ok:raise RuntimeError(r.stdout+r.stderr)
            return json.loads(r.stdout) if ok else None
        prior=None
        saved=None
        for _ in range(2):
            with tempfile.TemporaryFile() as logs:
                p=sp.Popen([binary,"start","--genesis-pin",pin],env=env,stdout=logs,stderr=logs)
                try:
                    deadline=time.monotonic()+80
                    while time.monotonic()<deadline:
                        if p.poll() is not None:raise RuntimeError("native node exited")
                        try:
                            with urllib.request.urlopen("http://127.0.0.1:27658/v1/monetary",timeout=2) as r:v=json.load(r)
                        except (OSError,ValueError):time.sleep(1);continue
                        if v["GenesisSHA256"]!=pin or v["Network"]!=id["Network"]:raise ValueError("wrong native node")
                        point=v["Point"]
                        if prior is not None and point["Height"]<=prior["Height"]:time.sleep(1);continue
                        assert point["MonetaryMembershipsVerified"]==3
                        assert int(point["Settlement"]["Gross"])-int(point["Settlement"]["RegularBurned"])==int(point["Settlement"]["Net"])
                        for method,path in (("POST","/v1/monetary"),("GET","/v1/monetary?height=2"),("GET","/status")):
                            try:
                                urllib.request.urlopen(urllib.request.Request("http://127.0.0.1:27658"+path,method=method),timeout=2)
                            except urllib.error.HTTPError as e:
                                assert e.code==403,e.code
                            else:raise AssertionError("unexpected native endpoint")
                        bundle=v["Proof"];checked=verify(bundle)
                        assert checked["Height"]==point["Height"] and checked["AppHash"]==point["AppHash"]
                        assert checked["MembershipsVerified"]==3 and not checked["HeldClaimsVerified"]
                        assert checked["Amounts"]=={k:point["Settlement"][k] for k in checked["Amounts"]}
                        verify(bundle,"0"*64,ok=False)
                        bad=json.loads(json.dumps(bundle));bad["Memberships"]["Supply"]["Value"]="AA=="
                        verify(bad,ok=False)
                        bad=json.loads(json.dumps(bundle));bad["Following"]["commit"]["signatures"][0]["signature"]="AA=="
                        verify(bad,ok=False)
                        if saved is not None:assert verify(saved[0])==saved[1]
                        saved=(bundle,checked);prior=point;break
                    else:raise RuntimeError("native checkpoint timeout")
                    run("start","--genesis-pin",pin,ok=False)
                finally:
                    if p.poll() is None:p.send_signal(signal.SIGTERM)
                    try:p.wait(timeout=20)
                    except sp.TimeoutExpired:p.kill();p.wait();raise
                    logs.seek(0);print(logs.read().decode(errors="replace"))
                assert p.returncode==0
        print(json.dumps({"network":id["Network"],"genesis_sha256":pin,"height":prior["Height"],"local_restart":True,"production_authorized":False}))
if __name__=="__main__":main()
