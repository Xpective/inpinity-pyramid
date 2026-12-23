import base64
import copy
import hashlib
import json
from pathlib import Path
import struct
import tempfile
import unittest

import relay_journal as j
import relay_ci_import as m

def h(value):
    return hashlib.sha256(str(value).encode()).hexdigest()

def fixture(networks=None):
    networks=networks or ["native","other-1"]
    p={s:{"network":networks[i],"genesis_sha256":h(s),"port":"transfer","channel":"channel-0"} for i,s in enumerate(("a","b"))}
    receipts=[];artifacts=[]
    sequence={"a":0,"b":0}
    for i,outcome in enumerate(("success","success","timeout","timeout","error","error","success")):
        src="a" if i in (0,2,4) else "b";dst=j.other(src)
        sequence[src]+=1;seq=sequence[src]
        rev=j.revision(p[dst]["network"]);data=b"fixture"
        packet={"source":src,"sequence":seq,"data_sha256":m.hash_bytes(data),"timeout_revision":rev,"timeout_height":100,
                "timeout_timestamp_ns":0,"commitment":m.hash_bytes(struct.pack(">QQQ",0,rev,100)+hashlib.sha256(data).digest())}
        actions=[("send","packet_send" if outcome=="success" else "timeout_send" if outcome=="timeout" else "error_ack_send")]
        actions+=([("timeout","timeout_refund")] if outcome=="timeout" else
                  [("receive_"+outcome,"packet_recv" if outcome=="success" else "error_ack_recv"),
                   ("ack_"+outcome,"packet_ack" if outcome=="success" else "error_ack_refund")])
        ack=b'{"result":"AQ=="}' if outcome=="success" else b'{"error":"fixture"}'
        for action,label in actions:
            side=dst if action.startswith("receive_") else src
            height=200+len(receipts)
            receipt={"Network":p[side]["network"],"Transition":label,"TxSHA256":h("tx"+str(height)),
                     "FollowingBlockHash":h("block"+str(height)),"Height":height}
            def proof(s,kind,value,at=height):
                return {"network":p[s]["network"],"height":at,"app_hash":h("root"+str(at)),
                        "following_block_hash":h("block"+str(at)),"timestamp_ns":at*1000000000,
                        "key_hex":f"{kind}/ports/transfer/channels/channel-0/sequences/{seq}".encode().hex(),
                        "value_hex":value,"proof":"AQ==","signed_header":{"header":{},"commit":{}}}
            if action=="send":
                proofs=[proof(src,"commitments",packet["commitment"])]
            elif action.startswith("receive_"):
                proofs=[proof(dst,"receipts","01"),proof(dst,"acks",m.hash_bytes(ack))]
            elif action.startswith("ack_"):
                proofs=[proof(src,"commitments",""),proof(dst,"acks",m.hash_bytes(ack),height-1)]
            else:
                proofs=[proof(src,"commitments",""),proof(dst,"receipts","",99)]
            artifact={"receipt":receipt,"action":action,"packet":packet,"proofs":proofs,"data_hex":data.hex(),
                      "ack_hex":ack.hex() if action.startswith(("receive_","ack_")) else ""}
            receipts.append(receipt);artifacts.append(base64.b64encode(j.canonical(artifact).encode()).decode())
    return {"schema":"inpinity.native-ibc-process-review.v1","test_binary_sha256":h("binary"),
            "separate_os_processes":True,"packet_relay_completed":True,"relay_transport":"loopback_http_jsonrpc",
            "production_authorized":False,"public_rpc_enabled":False,"external_relayer":False,"independent_operators_authenticated":False,
            "worker_pids":[1,2],"controller_pid":3,"directions":[{"Source":networks[0],"Destination":networks[1]},
            {"Source":networks[1],"Destination":networks[0]}],"genesis_sha256":[h("a"),h("b")],
            "handshake":{"BothConnectionsOpen":True,"BothChannelsOpen":True,"ChannelA":"channel-0","ChannelB":"channel-0",
                         "Transfers":{"Receipts":receipts,"JournalArtifacts":artifacts,"PacketsSettled":3,"TimeoutsSettled":2,"ErrorAcksSettled":2}}}

class ImportTest(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory();self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name);self.report=self.root/"report.json";self.db=self.root/"journal.sqlite"
    def write(self,doc):
        raw=j.canonical(doc).encode()
        self.report.write_bytes(raw)
        return m.hash_bytes(raw)
    def test_import_and_restore(self):
        pin=self.write(fixture())
        out=m.import_report(self.report,pin,self.db)
        self.assertEqual(out["records"],19);self.assertEqual(out["packets"],7)
        self.assertFalse(out["evidence_authenticated"] or out["broadcast_enabled"])
        status=j.status(self.db,out["head"])
        archive=self.root/"archive.json"
        j.export_archive(self.db,out["head"],archive)
        self.db.unlink()
        j.restore_archive(self.db,out["head"],archive)
        self.assertEqual(status,j.status(self.db,out["head"]))
        with self.assertRaises(ValueError):
            m.import_report(self.report,pin,self.db)
    def test_wrong_pin_and_tamper_no_publication(self):
        doc=fixture();pin=self.write(doc)
        with self.assertRaises(ValueError):
            m.import_report(self.report,h("wrong"),self.db)
        for field in ("receipt","proofs","data_hex"):
            bad=copy.deepcopy(doc)
            artifacts=bad["handshake"]["Transfers"]["JournalArtifacts"]
            artifact=json.loads(base64.b64decode(artifacts[0]))
            if field=="receipt":artifact["receipt"]["Height"]+=1
            elif field=="proofs":artifact["proofs"][0]["value_hex"]="00"
            else:artifact["data_hex"]="00"
            artifacts[0]=base64.b64encode(j.canonical(artifact).encode()).decode()
            with self.assertRaises(ValueError):
                m.import_report(self.report,self.write(bad),self.db)
            self.assertFalse(self.db.exists())
        self.write(doc)
        m.import_report(self.report,pin,self.db)

if __name__=="__main__":
    unittest.main()
