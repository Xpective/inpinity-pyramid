import base64
import hashlib
import unittest

import transaction_observation as tx
import wallet_observation as wallet


class TransactionObservationTest(unittest.TestCase):
    def setUp(self):
        self.raw=b"synthetic transaction bytes, not a signed SDK transaction"
        self.txid=hashlib.sha256(self.raw).hexdigest()
        self.result={"hash":self.txid.upper(),"tx":base64.b64encode(self.raw).decode(),
                     "height":"11","index":0,"tx_result":{"code":0}}
        self.calls=[]
        self.node="a"*40
        self.network=wallet.NETWORK
        self.height="12"

    def reader(self,port,path):
        self.calls.append((port,path))
        if path=="/status":
            return {"result":{"node_info":{"id":self.node,"network":self.network},
                              "sync_info":{"latest_block_height":self.height,"catching_up":False}}}
        if path!="/tx?hash=0x"+self.txid+"&prove=false" or port!=26657:
            raise AssertionError("unexpected upstream route")
        return {"result":self.result}

    def test_success_and_failure_are_observations(self):
        for code in (0,7):
            self.result["tx_result"]["code"]=code
            self.calls.clear()
            got=tx.observe(self.reader,self.txid)
            self.assertEqual(got["execution_reported"],"success" if code==0 else "failure")
            self.assertTrue(got["bytes_hash_verified"])
            for key in ("inclusion_proof_verified","execution_proof_verified","chain_finality_proven","broadcast_enabled"):
                self.assertFalse(got[key])
            self.assertEqual(len(self.calls),3)

    def test_invalid_hash_does_not_contact_node(self):
        for invalid in ("0x"+self.txid,self.txid.upper(),"../status","a"*63):
            with self.assertRaises(ValueError):
                tx.observe(self.reader,invalid)
        self.assertEqual(self.calls,[])

    def test_malformed_or_substituted_result(self):
        for key,bad in (("hash","b"*64),("tx","AAAA"),("tx","!"),("height","13"),("height","0"),
                        ("height",True),("index",-1),("index",2**32),("tx_result",{"code":True})):
            original=self.result[key]
            self.result[key]=bad
            with self.subTest(key=key,bad=bad), self.assertRaises(ValueError):
                tx.observe(self.reader,self.txid)
            self.result[key]=original

    def test_node_change(self):
        def changed(port,path):
            result=self.reader(port,path)
            if path.startswith("/tx?"):
                self.node="b"*40
            return result
        with self.assertRaises(ValueError):
            tx.observe(changed,self.txid)

    def test_wallet_uint256_bound(self):
        address="inpi1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqq79lxj5"
        amount=str(2**256-1)
        def reader(port,path):
            if port==26657:
                return self.reader(port,path)
            return {"balances":[{"denom":"stake","amount":amount}],"pagination":{"next_key":None}}
        self.assertEqual(wallet.observe(reader,address)["balances"][0]["amount"],amount)
        amount=str(2**256)
        with self.assertRaises(ValueError):
            wallet.observe(reader,address)
