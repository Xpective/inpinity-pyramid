import json,tempfile,unittest,copy
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from block_evidence import digest
import native_genesis_candidate as g
import testnet_operator_review as o
import testnet_review_kit as k
from test_native_release_candidate import NativeReleaseCandidateTest

class ReviewKitTest(unittest.TestCase):
    def test_deterministic_public_review_kit(self):
        NativeReleaseCandidateTest.setUpClass()
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);genesis=root/"genesis.json";binary=root/"fixture-binary"
            genesis.write_text(json.dumps(NativeReleaseCandidateTest.doc));binary.write_bytes(b"synthetic-not-executable")
            manifest=g.inspect(genesis,binary,"b"*40);mp=manifest["manifest_sha256"];b=manifest["body"]
            accounts={"schema":"inpinity.native-genesis-accounts.review.v1","genesis_sha256":b["genesis_sha256"],"network":b["chain_id"],
                      "supply_units":str(14*10**18),"bonded_units":str(4*10**18),"nonbonded_balance_units":str(10*10**18),
                      "auth_accounts":1,"balance_accounts":2,"validators":4,"delegations":4,"total_power":"4",
                      "direct_bonded_profile":True,"production_authorized":False}
            ap=digest(accounts);rows=[];keys={}
            for i,v in enumerate(b["validators"]):
                key=Ed25519PrivateKey.generate();pub=key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw).hex();keys[pub]=key
                rows.append({"validator_address":v["address"],"node_id":str(i+1)*40,"review_key":pub,"operator_label":"op-"+str(i),"failure_domain":"fd-"+str(i)})
            roster=o.roster(manifest,mp,rows);rp=digest(roster);att=[]
            for row in roster["operators"]:
                st=o.statement(roster,row);att.append({"statement":st,"signature":keys[row["review_key"]].sign(o.DOMAIN+o.canonical(st)).hex()})
            args=(genesis,binary,manifest,mp,accounts,ap,rows,rp,att)
            a=k.package(*args,root/"a.tar")
            b2=k.package(genesis,binary,manifest,mp,accounts,ap,list(reversed(rows)),rp,list(reversed(att)),root/"b.tar")
            self.assertEqual(a,b2);self.assertEqual((root/"a.tar").read_bytes(),(root/"b.tar").read_bytes())
            self.assertFalse(a["body"]["deployment_authorized"])
            with self.assertRaises(ValueError):k.package(*args,root/"a.tar")
            bad=copy.deepcopy(accounts);bad["bonded_units"]="1"
            with self.assertRaises(ValueError):k.account_scope(bad,b,digest(bad))
            binary.write_bytes(b"changed")
            with self.assertRaises(ValueError):k.package(*args,root/"bad.tar")
            self.assertFalse((root/"bad.tar").exists())
