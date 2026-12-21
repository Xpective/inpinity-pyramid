import unittest
from copy import deepcopy
import struct
import witness_bitcoin as b
import witness_ethereum as e
import witness_external as w

PIN="1"*64

def fixture():
    # A synthetic stripped transaction, no valid spend or real Bitcoin chain.
    tx=struct.pack("<I",2)+b"\x01"+bytes(36)+b"\x01\x51"+bytes(4)+b"\x01"+bytes(8)+b"\x22"+b.op_return(PIN)+bytes(4)
    root=b.sha2(tx);prev=bytes(32);headers=[]
    for i in range(6):
        base=struct.pack("<I",1)+prev+root+struct.pack("<II",i+1,0x207fffff)
        for n in range(1000):
            h=base+struct.pack("<I",n)
            prev=b.sha2(h)
            if int.from_bytes(prev,"little")<=b.REGTEST_LIMIT:break
        else:raise AssertionError("fixture mining failed")
        headers.append(h.hex())
    return {"network":"bitcoin-regtest-fixture","stripped_tx":tx.hex(),"tx_index":0,"tx_count":1,"siblings":[],"headers":headers},prev[::-1].hex()

class BitcoinTest(unittest.TestCase):
    def test_inclusion(self):
        proof,tip=fixture()
        r=b.verify(proof,PIN,trusted_tip=tip,network=proof["network"])
        self.assertEqual(r["status"],"confirmed_relative_to_trusted_tip")
        self.assertEqual(r["confirmations_relative_to_tip"],6)
        self.assertFalse(r["canonical_chain_independently_verified"])
        for badpin,badtip in [("2"*64,tip),(PIN,"0"*64)]:
            with self.assertRaises(ValueError):b.verify(proof,badpin,trusted_tip=badtip,network=proof["network"])
        with self.assertRaises(ValueError):b.verify(proof,PIN,trusted_tip=tip,network="bitcoin-mainnet")
        altered=deepcopy(proof);altered["headers"][2]=altered["headers"][0]
        with self.assertRaises(ValueError):b.verify(altered,PIN,trusted_tip=tip,network=proof["network"])
        altered=deepcopy(proof);altered["stripped_tx"]+="00"
        with self.assertRaises(ValueError):b.verify(altered,PIN,trusted_tip=tip,network=proof["network"])
    def test_merkle_shape(self):
        a,b2,c=(b.sha2(x) for x in (b"a",b"b",b"c"))
        ab=b.sha2(a+b2)
        root=b.sha2(ab+b.sha2(c+c))
        self.assertEqual(b.merkle(c,2,3,[c[::-1].hex(),ab[::-1].hex()]),root)
        with self.assertRaises(ValueError):b.merkle(c,2,3,[a[::-1].hex(),ab[::-1].hex()])
        with self.assertRaises(ValueError):b.merkle(a,0,2,[a[::-1].hex()])

class EthereumTest(unittest.TestCase):
    def test_fail_closed(self):
        p={"schema":e.SCHEMA,"chain_id":1,"contract":"a"*40,"checkpoint_sha256":PIN,
           "receipt_index":0,"light_client_update_ssz":"01","execution_branch_ssz":"01","receipt_trie_proof":"01",
           "beacon_verified":True,"confirmations":100000}
        for k in ("execution_block_hash","receipts_root","transaction_hash","beacon_block_root"):p[k]="b"*64
        r=e.inspect(p,PIN,chain_id=1,contract="a"*40,beacon_trust_root="c"*64)
        self.assertFalse(r["finalized"])
        self.assertEqual(r["status"],"pending")
        with self.assertRaises(ValueError):e.inspect(p,PIN,chain_id=2,contract="a"*40,beacon_trust_root="c"*64)

class SchedulerTest(unittest.TestCase):
    def event(self,i,at,kind="attempt",network="bitcoin"):
        return dict(id=f"{i:064x}",at=at,kind=kind,network=network,tx="a"*64)
    def test_retry_replay_and_reorg(self):
        j=w.Journal.open(PIN,100)
        ev=self.event(1,100);j=j.apply(ev)
        self.assertIs(j.apply(ev),j)
        with self.assertRaises(ValueError):j.apply(dict(ev,at=101))
        with self.assertRaises(ValueError):j.apply(self.event(2,101))
        for i in range(2,6):j=j.apply(self.event(i,100+(i-1)*w.RETRY))
        with self.assertRaises(ValueError):j.apply(self.event(6,100+5*w.RETRY))
        self.assertEqual(j.report(100+5*w.RETRY)["statuses"]["bitcoin"],"failed")
        restored=w.replay(PIN,100,[self.event(i,100+(i-1)*w.RETRY) for i in range(1,6)],j.head)
        self.assertEqual(restored.report(100+5*w.RETRY),j.report(100+5*w.RETRY))
        with self.assertRaises(ValueError):w.replay(PIN,100,[],"0"*64)
        d=w.demo(PIN)
        self.assertEqual(d["before"]["overall"],"double-anchored")
        self.assertEqual(d["after_reorg"]["overall"],"single-anchored-eth")
        self.assertFalse(d["before"]["broadcast"])
    def test_status_and_simulation(self):
        self.assertEqual(w.combined("failed","pending"),"pending")
        self.assertEqual(w.combined("failed","failed"),"failed")
        self.assertEqual(w.combined("delayed","pending"),"delayed")
        r=w.simulation()
        self.assertEqual(r["rows"][2]["checkpoints"],1314000)
        self.assertEqual(r["batch_interval_seconds"],864000)
        self.assertFalse(r["batch_policy_active"])

class BatchTest(unittest.TestCase):
    def test_batch_membership(self):
        import witness_batch as batch
        pins=[f"{i:064x}" for i in range(1,146)]
        root,_=batch.tree("test","a"*64,1000,pins)
        for i in (0,1,143,144):
            p=batch.prove("test","a"*64,1000,pins,i)
            args=dict(network="test",fingerprint="a"*64,height=(i+1)*1000,pin=pins[i])
            self.assertTrue(batch.verify(p,root,**args))
            with self.assertRaises(ValueError):batch.verify(p,root,**dict(args,height=200000))
            bad=deepcopy(p);bad["siblings"][0]="0"*64
            with self.assertRaises(ValueError):batch.verify(bad,root,**args)
        with self.assertRaises(ValueError):batch.tree("test","a"*64,1000,[PIN,PIN])
