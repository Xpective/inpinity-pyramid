import copy
import unittest

from contract_event_reader import digest
from transaction_evidence import normalize_observation, observe_evm_receipt


class TestTransactionEvidence(unittest.TestCase):
    def network(self,family,reference,genesis,caps):
        return {"family":family,"reference":reference,"genesis_hash":genesis,
                "runtime_version":"v1","capability_pin":"c"*64,"capabilities":caps}

    def obs(self,tx,pos):
        return {"tx":tx,"height":10,"block_hash":"d"*64,"position":pos,"payload_pin":"e"*64}

    def test_native_scope_and_version(self):
        n=self.network("cosmos","fixture-1","a"*64,["event-read","ibc-route"])
        o=self.obs("b"*64,{"message":0,"event":1})
        a=normalize_observation(n,"cosmos-message-v1",o,digest(o))
        m=copy.deepcopy(n);m["runtime_version"]="v2";m["capability_pin"]="f"*64
        p=copy.deepcopy(o);p["height"]=11;p["block_hash"]="7"*64
        b=normalize_observation(m,"cosmos-message-v1",p,digest(p))
        self.assertEqual(a["body"]["evidence_id"],b["body"]["evidence_id"])
        self.assertNotEqual(a["report_sha256"],b["report_sha256"])
        self.assertFalse(b["body"]["settlement_authorized"])
        self.assertFalse(b["body"]["finality_verified"])
        for bad in ("foreign-adapter","wrong-pin","position","unlisted","capability"):
            x=copy.deepcopy(o);net=copy.deepcopy(n);adapter="cosmos-message-v1"
            if bad=="foreign-adapter":adapter="evm-receipt-log-v1"
            if bad=="unlisted":adapter="cosmos-message-v2"
            if bad=="position":x["position"]["event"]=True
            if bad=="capability":net["capabilities"]=["ibc-route"]
            with self.assertRaises(ValueError):
                normalize_observation(net,adapter,x,"1"*64 if bad=="wrong-pin" else digest(x))

    def test_solana_and_ibc_positions(self):
        n=self.network("solana","1"*31+"2","0"*63+"1",["instruction-read"])
        o=self.obs("1"*63+"2",{"outer":0,"inner":None})
        a=normalize_observation(n,"solana-instruction-v1",o,digest(o))
        p=copy.deepcopy(o);p["position"]["inner"]=0
        b=normalize_observation(n,"solana-instruction-v1",p,digest(p))
        self.assertNotEqual(a["body"]["evidence_id"],b["body"]["evidence_id"])
        sdk=self.network("cosmos","fixture-1","a"*64,["ibc-route"])
        q=self.obs("b"*64,{"port":"transfer","channel":"channel-0","sequence":1})
        a=normalize_observation(sdk,"ibc-source-packet-v1",q,digest(q))
        r=copy.deepcopy(q);r["tx"]="f"*64
        b=normalize_observation(sdk,"ibc-source-packet-v1",r,digest(r))
        self.assertEqual(a["body"]["evidence_id"],b["body"]["evidence_id"])
        self.assertNotEqual(a["report_sha256"],b["report_sha256"])

    def test_evm_existing_reader(self):
        n=self.network("evm","1","a"*64,["event-read"])
        ctx={"chain_id":"0x1","genesis_hash":"0x"+"a"*64,"block_hash":"0x"+"b"*64,
             "tx_hash":"0x"+"c"*64,"block_number":"0xa","transaction_index":"0x0"}
        r={"blockHash":ctx["block_hash"],"transactionHash":ctx["tx_hash"],"blockNumber":"0xa",
           "transactionIndex":"0x0","status":"0x1"}
        r["logs"]=[{"removed":False,"blockHash":r["blockHash"],"transactionHash":r["transactionHash"],
                    "blockNumber":"0xa","transactionIndex":"0x0","logIndex":"0x0","address":"0x"+"d"*40,
                    "topics":["0x"+"e"*64],"data":"0x"}]
        rows=observe_evm_receipt(n,r,ctx)
        self.assertEqual(len(rows),1)
        self.assertFalse(rows[0]["evidence"]["body"]["inclusion_verified"])
        self.assertEqual(rows[0]["evidence"]["body"]["position"],{"receipt_log":0})
        wrong=copy.deepcopy(n);wrong["reference"]="8453"
        with self.assertRaises(ValueError):
            observe_evm_receipt(wrong,r,ctx)
        r["logs"][0]["removed"]=True
        with self.assertRaises(ValueError):
            observe_evm_receipt(n,r,ctx)


if __name__=="__main__":
    unittest.main()
