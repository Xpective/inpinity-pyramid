import unittest
from unittest.mock import patch
from pathlib import Path
import tempfile
from block_evidence import ROOT,digest
import pyramid_pool_lab as pool
import asset_route_lab as route
import upgrade_manifest_lab as upgrade
import storage_oracle_lab as storage

class IntegrationLabsTest(unittest.TestCase):
    def test_pool_conservation_and_lock(self):
        with patch.object(pool,"verify",return_value=("fixture",ROOT,1,1,1)):
            p=pool.Ledger.open(None,1000,1000,{"a":[1000,1000],"b":[0,100]})
        p=p.apply("1","a","add",1000,1000)
        with self.assertRaises(ValueError):p.apply("2","b","withdraw",1)
        with self.assertRaises(ValueError):p.apply("2","b","buy_inpi",101,1)
        q=p.apply("2","b","buy_inpi",100,1)
        self.assertGreaterEqual(q.pool.x*q.pool.y,p.pool.x*p.pool.y)
        with self.assertRaises(ValueError):q.apply("2","b","buy_inpi",1,1)
        self.assertTrue(q.apply("3","a","withdraw",q.lp["a"]).report()["conserved"])
        self.assertEqual(p.wallets["b"],[0,100])
    def test_route_refund_and_replay(self):
        r=route.demo()
        self.assertEqual(r["coverage"]["native_free"],"930")
        self.assertEqual(r["coverage"]["vouchers"]["a"],"70")
        a=route.Route("source","target","inpi","channel-0")
        e=dict(id="e1",kind="send",route="a",sequence=1,units=10)
        with self.assertRaises(ValueError):route.replay({"a":a},100,[e,dict(e,id="e2")])
        with self.assertRaises(ValueError):route.replay({"a":a,"b":a},100,[])
    def test_upgrade_pinned_binary(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/"chaind";p.write_bytes(b"not executable")
            h,n=upgrade.binary_hash(p)
            doc=dict(schema=upgrade.SCHEMA,network="fixture",genesis_root=ROOT,name="v2",height=100,
                     source_revision="a"*40,target_revision="b"*40,binary_sha256=h,binary_bytes=n,migration_spec_sha256="c"*64)
            pin=digest(doc)
            self.assertFalse(upgrade.verify(doc,pin,p,"fixture",99,"a"*40)["upgrade_ready"])
            with self.assertRaises(ValueError):upgrade.verify(doc,pin,p,"fixture",100,"a"*40)
            p.write_bytes(b"changed")
            with self.assertRaises(ValueError):upgrade.verify(doc,pin,p,"fixture",99,"a"*40)
    def test_storage_and_oracle(self):
        data=b"x"*70000;m=storage.manifest(data);pin=digest(m)
        self.assertTrue(storage.audit(m,pin,data,"challenge")["all_bytes_verified"])
        with self.assertRaises(ValueError):storage.audit(m,pin,data+b"x","challenge")
        obs=[dict(source=s,asset="asset",unit="quote",at=100,numerator=n,denominator=1,evidence=digest([s,n]))
             for s,n in zip("abc",[1,2,100])]
        self.assertEqual(storage.oracle("asset","quote",100,10,obs,set("abc"))["median"],"2")
        self.assertIsNone(storage.oracle("asset","quote",111,10,obs,set("abc"))["median"])
        with self.assertRaises(ValueError):storage.oracle("asset","quote",100,10,[obs[0]]*3,set("abc"))

    def test_supply_bound_journal_and_evidence_replay(self):
        a=route.Route("source","target","inpi","channel-0")
        self.assertNotEqual(route.replay({"a":a},100,[])["head"],route.replay({"a":a},101,[])["head"])
        obs=[dict(source=s,asset="asset",unit="quote",at=100,numerator=2,denominator=1,evidence="a"*64) for s in "abc"]
        with self.assertRaises(ValueError):storage.oracle("asset","quote",100,10,obs,set("abc"))

    def test_migration_spec_pin(self):
        import hashlib
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/"chaind";p.write_bytes(b"fixture")
            h,n=upgrade.binary_hash(p);spec=b"candidate only"
            doc=dict(schema=upgrade.SCHEMA,network="fixture",genesis_root=ROOT,name="v2",height=100,
                     source_revision="a"*40,target_revision="b"*40,binary_sha256=h,binary_bytes=n,
                     migration_spec_sha256=hashlib.sha256(spec).hexdigest())
            self.assertTrue(upgrade.verify(doc,digest(doc),p,"fixture",99,"a"*40,migration_spec=spec)["migration_spec_verified"])
            with self.assertRaises(ValueError):upgrade.verify(doc,digest(doc),p,"fixture",99,"a"*40,migration_spec=b"changed")
