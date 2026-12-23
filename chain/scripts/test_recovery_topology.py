import copy,unittest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from block_evidence import digest
import testnet_operator_review as o
import testnet_recovery_checkpoint as r
import testnet_private_topology as t
from test_native_release_candidate import NativeReleaseCandidateTest

class RecoveryTopologyTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        NativeReleaseCandidateTest.setUpClass()
        fixture=NativeReleaseCandidateTest()
        doc=copy.deepcopy(fixture.doc);doc["chain_id"]="inpinity-testnet-review-abcdef123456"
        cls.manifest=fixture.manifest(doc);cls.mp=cls.manifest["manifest_sha256"];cls.b=cls.manifest["body"]
        cls.rows=[];cls.keys={}
        for i,v in enumerate(cls.b["validators"]):
            key=Ed25519PrivateKey.generate();pub=key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw).hex()
            cls.keys[pub]=key
            cls.rows.append({"validator_address":v["address"],"node_id":str(i+1)*40,"review_key":pub,"operator_label":"op-"+str(i),"failure_domain":"fd-"+str(i)})
        reg=o.roster(cls.manifest,cls.mp,cls.rows);cls.rp=digest(reg)
        cls.att=[]
        for row in reg["operators"]:
            s=o.statement(reg,row);cls.att.append(cls.sign(o.DOMAIN,s,row))
    @classmethod
    def sign(cls,domain,s,row):
        return {"statement":s,"signature":cls.keys[row["review_key"]].sign(domain+o.canonical(s)).hex()}
    def test_external_recovery_chain(self):
        row=self.rows[0];addr=row["validator_address"]
        audit={"Schema":"inpinity.validator-signer-watermark.v1","GenesisSHA256":self.b["genesis_sha256"],"ValidatorAddress":addr.lower(),"StateSHA256":"a"*64,"Height":12,"Round":0,"Step":3,"ProductionAuthorized":False}
        proof={"Schema":"inpinity.four-native-verified.v1","Network":self.b["chain_id"],"GenesisSHA256":self.b["genesis_sha256"],"MembershipsVerified":3,"ProductionAuthorized":False,"Height":10,"BlockHash":"b"*64,"FollowingBlockHash":"c"*64,"AppHash":"d"*64}
        args=(self.manifest,self.mp,self.rows,self.rp,self.att,addr)
        s=r.statement(*args,audit,proof,"e"*64,"f"*64);receipt=self.sign(r.DOMAIN,s,row);pin=digest(receipt)
        self.assertEqual(r.check_receipt(receipt,pin,self.mp,self.rp,row),s)
        nxt=dict(audit,Height=13,StateSHA256="1"*64)
        self.assertEqual(r.statement(*args,nxt,proof,"e"*64,"f"*64,receipt,pin)["sequence"],2)
        for bad in (dict(audit,Height=11),dict(audit,StateSHA256="2"*64)):
            with self.assertRaises(ValueError):r.statement(*args,bad,proof,"e"*64,"f"*64,receipt,pin)
        with self.assertRaises(ValueError):r.statement(*args,nxt,dict(proof,AppHash="0"*64),"e"*64,"f"*64,receipt,pin)
        with self.assertRaises(ValueError):r.statement(*args,nxt,proof,"e"*64,"f"*64,receipt,"0"*64)
        bad=dict(receipt,signature="0"*128)
        with self.assertRaises(ValueError):r.check_receipt(bad,digest(bad),self.mp,self.rp,row)
    def test_private_topology(self):
        hosts=[{"validator_address":row["validator_address"],"private_ipv4":"10.20.0."+str(i+1),"p2p_port":27660} for i,row in enumerate(self.rows)]
        args=(self.manifest,self.mp,self.rows,self.rp,self.att)
        p=t.build(*args,hosts);pin=p["plan_sha256"]
        self.assertEqual(p,t.build(*args,list(reversed(hosts))))
        self.assertTrue(all(len(n["proposed_persistent_peers"])==3 and not n["public_rpc"] for n in p["body"]["nodes"]))
        ack=[self.sign(t.DOMAIN,t.statement(p,n),n) for n in p["body"]["nodes"]]
        self.assertEqual(t.verify(p,pin,ack)["review_signatures_verified"],4)
        self.assertFalse(t.verify(p,pin,ack)["deployment_authorized"])
        with self.assertRaises(ValueError):t.verify(p,pin,ack[:3])
        for ip in ("127.0.0.1","8.8.8.8","10.20.0.1"):
            bad=copy.deepcopy(hosts);bad[1]["private_ipv4"]=ip
            with self.assertRaises(ValueError):t.build(*args,bad)
        with self.assertRaises(ValueError):t.verify(p,"0"*64,ack)


    def test_installation_profile_and_explicit_tcp_preflight(self):
        import json,tempfile
        from pathlib import Path
        import testnet_private_preflight as f
        import native_genesis_candidate as g
        fixture=NativeReleaseCandidateTest()
        doc=copy.deepcopy(fixture.doc);doc["chain_id"]="inpinity-testnet-review-abcdef123456"
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);genesis=root/"genesis.json";binary=root/"binary"
            genesis.write_text(json.dumps(doc));binary.write_bytes(b"fixture")
            manifest=g.inspect(genesis,binary,"b"*40);mp=manifest["manifest_sha256"]
            reg=o.roster(manifest,mp,self.rows);rp=digest(reg)
            att=[self.sign(o.DOMAIN,o.statement(reg,row),row) for row in reg["operators"]]
            hosts=[{"validator_address":row["validator_address"],"private_ipv4":"10.20.0."+str(i+1),"p2p_port":27660} for i,row in enumerate(self.rows)]
            plan=t.build(manifest,mp,self.rows,rp,att,hosts)
            ack=[self.sign(t.DOMAIN,t.statement(plan,n),n) for n in plan["body"]["nodes"]]
            profile=f.profile(plan,plan["plan_sha256"],ack,self.rows[0]["validator_address"])
            b=profile["body"];pin=profile["profile_sha256"]
            self.assertTrue(b["private_runtime_available_in_source"]);self.assertFalse(b["supplied_binary_runtime_verified"])
            def write(path,sections):
                path.write_text("\n".join("["+name+"]\n"+"\n".join(k+" = "+json.dumps(v) for k,v in values.items()) for name,values in sections.items()))
            config=root/"config.toml";app=root/"app.toml"
            write(config,b["expected_config"]);write(app,b["expected_app"])
            calls=[]
            def connect(local,peer,timeout):
                calls.append((local,peer["ip"],timeout));return len(calls)!=2
            args=(profile,pin,genesis,binary,config,app)
            result=f.preflight(*args,connect=connect)["body"];self.assertFalse(result["tcp_probe_performed"]);self.assertEqual(calls,[])
            with self.assertRaises(ValueError):f.preflight(*args,probe=True,connect=connect)
            result=f.preflight(*args,probe=True,confirm=True,connect=connect)["body"]
            self.assertEqual(len(calls),3);self.assertFalse(result["all_three_tcp_connected"])
            self.assertFalse(result["peer_identity_authenticated"]);self.assertFalse(result["deployment_authorized"])
            bad=copy.deepcopy(b["expected_config"]);bad["rpc"]["laddr"]="tcp://0.0.0.0:26657";write(config,bad)
            with self.assertRaises(ValueError):f.preflight(*args,probe=True,confirm=True,connect=connect)
            self.assertEqual(len(calls),3)
            write(config,b["expected_config"]);binary.write_bytes(b"changed")
            with self.assertRaises(ValueError):f.preflight(*args)


    def test_signed_peer_observations(self):
        import testnet_peer_evidence as p
        hosts=[{"validator_address":row["validator_address"],"private_ipv4":"10.20.0."+str(i+1),"p2p_port":27660} for i,row in enumerate(self.rows)]
        plan=t.build(self.manifest,self.mp,self.rows,self.rp,self.att,hosts);pin=plan["plan_sha256"]
        ack=[self.sign(t.DOMAIN,t.statement(plan,n),n) for n in plan["body"]["nodes"]]
        nodes=plan["body"]["nodes"]
        point={"Height":10,"BlockHash":"a"*64,"FollowingBlockHash":"b"*64,"AppHash":"c"*64}
        verified={"Schema":"inpinity.four-native-verified.v1","Network":self.b["chain_id"],"GenesisSHA256":self.b["genesis_sha256"],
                  "MembershipsVerified":3,"ProductionAuthorized":False,**point}
        observations=[]
        for i,n in enumerate(nodes):
            observations.append({"Schema":"inpinity.local-validator-observation.v1","Network":self.b["chain_id"],
               "GenesisSHA256":self.b["genesis_sha256"],"ValidatorAddress":n["validator_address"].lower(),"NodeID":n["node_id"],
               "PeerPolicySHA256":pin,"PrivateTopology":True,"Running":True,"CatchingUp":False,"ProductionAuthorized":False,
               "IndependentOperatorsAuthenticated":False,"PublicRPCEnabled":False,"Slot":i+1,"RosterSHA256":"d"*64,"LatestHeight":12,
               "AuthenticatedPeers":[{"NodeID":other["node_id"],"RemoteIP":other["private_ipv4"],"Outbound":True,"IdentityAndAddressMatch":True}
                                     for other in nodes if other!=n],"Point":point,"Proof":verified})
        def fixture_verify(proof):return proof
        args=(self.manifest,self.mp,self.rows,self.rp,self.att,hosts,pin,ack,"e"*64)
        statements=p.build(*args,observations,fixture_verify)
        sigs=[self.sign(p.DOMAIN,s,next(x for x in self.rows if x["validator_address"]==s["validator_address"])) for s in statements]
        report=p.signed_review(statements,self.rows,sigs)["body"]
        self.assertEqual(report["reported_authenticated_peer_links"],12)
        self.assertFalse(report["live_peer_connections_independently_verified"])
        self.assertFalse(report["production_authorized"])
        with self.assertRaises(ValueError):p.signed_review(statements,self.rows,sigs[:3])
        bad=copy.deepcopy(observations);bad[0]["AuthenticatedPeers"][0]["RemoteIP"]="8.8.8.8"
        with self.assertRaises(ValueError):p.build(*args,bad,fixture_verify)
        bad=copy.deepcopy(observations);bad[0]["Proof"]["AppHash"]="0"*64
        with self.assertRaises(ValueError):p.build(*args,bad,fixture_verify)
        modified=copy.deepcopy(statements);modified[0]["challenge"]="0"*64
        with self.assertRaises(ValueError):p.signed_review(modified,self.rows,sigs)
