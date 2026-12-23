import base64,copy,json,tempfile,unittest
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from block_evidence import digest
import native_genesis_candidate as g
import native_supply_release_review as s
import testnet_operator_review as o

class NativeReleaseCandidateTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.trail=g.release.build_trail(g.release.BASE);cls.proof=g.freeze.inspect(g.freeze.PIN)
        payload={x["kind"]:x["payload"] for x in cls.trail["steps"]}
        enc=lambda v:base64.b64encode(v).decode()
        p=dict(schema_version=1,genesis_complete_rows="1000",genesis_slot_count="1000000",genesis_slot_root=enc(bytes.fromhex(g.ROOT)))
        for k,integer in (("pi","3"),("phi","1")):
            p[k+"_integer_part"]=integer;p[k+"_digits_gzip"]=enc((g.release.BASE/(k+"_dec.bin.gz")).read_bytes())
            p[k+"_digits_sha256"]=enc(bytes.fromhex(payload[k+"_uncompressed_digits"]["sha256"]));p[k+"_digits_uncompressed_length"]="1000000"
        vals=[]
        for i in range(4):
            key=bytes([i+1])*32;vals.append({"address":g.sha(key)[:40].upper(),"pub_key":{"type":"tendermint/PubKeyEd25519","value":enc(key)},"power":"1"})
        coin={"denom":"uinpi","amount":str(14*10**18)}
        cls.doc={"chain_id":"inpinity-testnet-review","initial_height":"1","validators":vals,"app_hash":"",
                 "app_state":{"pyramid":p,"bank":{"balances":[{"address":"fixture","coins":[coin]}],"supply":[coin]},
                              "staking":{"params":{"bond_denom":"uinpi"}},"mint":{"params":{"mint_denom":"uinpi"}},
                              "gov":{"params":{"min_deposit":[coin],"expedited_min_deposit":[coin]}}}}
    def manifest(self,doc=None):
        return g.build(json.dumps(self.doc if doc is None else doc).encode(),"a"*64,100,"b"*40,self.trail,self.proof)
    def test_candidate(self):
        v=self.manifest();b=v["body"]
        self.assertEqual(v["manifest_sha256"],digest(b));self.assertEqual(b["used_decimal_digits_per_constant"],999999)
        self.assertEqual(b["required_power"],"3");self.assertFalse(b["mainnet_authorized"])
        for path,value in (("chain_id","inpinity-pyramid-1"),("initial_height","2"),("app_state.pyramid.pi_digits_gzip","AAAA"),
                           ("app_state.staking.params.bond_denom","stake"),("app_state.bank.supply",[]),("validators.0.power","100")):
            if path=="app_state.bank.supply":continue # SDK permits undeclared supply.
            d=copy.deepcopy(self.doc);x=d;*parents,key=path.split(".")
            for k in parents:x=x[int(k)] if isinstance(x,list) else x[k]
            x[key]=value
            with self.subTest(path=path),self.assertRaises(ValueError):self.manifest(d)
        d=copy.deepcopy(self.doc);d["validators"][1]=d["validators"][0]
        with self.assertRaises(ValueError):self.manifest(d)
        with self.assertRaises(ValueError):g.validate_manifest(v,"0"*64)
    def test_supply_review(self):
        v=self.manifest();p=v["manifest_sha256"]
        categories=["BANK_SUPPLY_PRIMITIVE_REVIEW","IBC_NATIVE_ESCROW_VOUCHER_SEPARATION_REVIEW","UNCLASSIFIED_MANUAL_REVIEW"]
        flags={"RuntimeCoverageVerified":False,"ProductionAuthorized":False,"ReleaseReady":False}
        c={"Schema":"inpinity.supply-coverage-review.v1","SourceSHA256":"a"*64,"RegistrySHA256":"b"*64,
           "Total":3,"Pending":3,"Unclassified":1,"Rules":[{"Category":k} for k in categories],
           "Entries":[{"ID":str(i+1)*64,"SiteIndex":i,"Category":k,"Status":"OPEN_SITE_REVIEW"} for i,k in enumerate(categories)],**flags}
        report={"Schema":"inpinity.supply-path-inventory.study.v1","SourceSHA256":"a"*64,"Sites":[{"Review":k} for k in categories],"Coverage":c,**flags}
        raw=json.dumps(report).encode()
        out=s.build(v,p,raw,g.sha(raw))["body"]
        self.assertEqual(out["pending_sites"],3);self.assertEqual(out["points"][0]["issued"],"0")
        self.assertEqual(out["points"][1]["issued"],str(100*10**18))
        self.assertFalse(out["runtime_coverage_verified"])
        c["Entries"][0]["Status"]="CLOSED";raw=json.dumps(report).encode()
        with self.assertRaises(ValueError):s.build(v,p,raw,g.sha(raw))
    def test_operator_enrollment(self):
        v=self.manifest();p=v["manifest_sha256"];keys={};rows=[]
        for i,val in enumerate(v["body"]["validators"]):
            key=Ed25519PrivateKey.generate();pub=key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw).hex()
            keys[pub]=key
            rows.append({"validator_address":val["address"],"node_id":str(i+1)*40,"review_key":pub,
                         "operator_label":"operator-"+str(i),"failure_domain":"domain-"+str(i)})
        reg=o.roster(v,p,rows);rp=digest(reg)
        sigs=[]
        for row in reg["operators"]:
            b=o.statement(reg,row);sigs.append({"statement":b,"signature":keys[row["review_key"]].sign(o.DOMAIN+o.canonical(b)).hex()})
        out=o.verify(v,p,rows,rp,sigs)["body"]
        self.assertTrue(out["all_single_outages_retain_quorum"])
        self.assertFalse(out["independent_operators_authenticated"])
        self.assertFalse(out["deployment_authorized"])
        with self.assertRaises(ValueError):o.verify(v,p,rows,rp,sigs[:3])
        bad=copy.deepcopy(sigs);bad[0]["signature"]="0"*128
        with self.assertRaises(ValueError):o.verify(v,p,rows,rp,bad)
        bad=copy.deepcopy(rows);bad[1]["failure_domain"]=bad[0]["failure_domain"]
        with self.assertRaises(ValueError):o.roster(v,p,bad)
