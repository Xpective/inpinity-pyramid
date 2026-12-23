import copy
import json
from pathlib import Path
import tempfile
import unittest
import relay_ci_import as ri
import relay_fixture_journal as fj
from test_relay_ci_import import fixture as packet_fixture
import supply_certificate as s

def fixture():
    h="a"*64; nets=(s.SOURCE,s.DEST)
    n=0
    def tx():
        nonlocal n
        n+=1
        return f"{n:064x}"
    def rows(labels):
        return [{"Transition":kind,"Network":nets[i],"Height":10+j,"TxSHA256":tx(),"FollowingBlockHash":h}
                for j,(kind,i) in enumerate(labels)]
    def true(*keys):return dict.fromkeys(keys,True)
    r={"Schema":"inpinity.supply-path-inventory.study.v1","SourceSHA256":h,
       "RuntimeCoverageVerified":False,"ProductionAuthorized":False,"ReleaseReady":False,
       "Sites":[{"Review":"IBC_NATIVE_ESCROW_VOUCHER_SEPARATION_REVIEW"}]}
    r["Coverage"]={"Schema":"inpinity.supply-coverage-review.v1","SourceSHA256":h,"RegistrySHA256":h,
                   "Total":1,"Pending":1,"Unclassified":0,"RuntimeCoverageVerified":False,"ProductionAuthorized":False,"ReleaseReady":False,
                   "Entries":[{"ID":h,"SiteIndex":0,"Category":r["Sites"][0]["Review"],"Status":"OPEN_SITE_REVIEW"}]}
    directions=[{"Source":nets[i],"Destination":nets[1-i],"ClientID":"07-tendermint-0","SourceHeight":2,
                 "DestinationHeight":5,"MembershipsVerified":3,"CreateTx":tx(),"UpdateTx":tx(),"SourceAppHash":h,"DestinationAppHash":h,
                 **true("InvalidUpdateRejected","ClientCommitted","DestinationMembershipVerified")} for i in range(2)]
    handshake={"ConnectionA":"connection-0","ConnectionB":"connection-0","ChannelA":"channel-0","ChannelB":"channel-0",
        "ClientUpdates":8,"StateMemberships":8,"NonMemberships":0,"ProductionAuthorized":False,
        **true("BothConnectionsOpen","BothChannelsOpen","WrongConnectionPathRejected","WrongChannelVersionRejected","ReplayRejected","PacketRelayCompleted")}
    handshake["Receipts"]=rows([(p+"_"+k,i%2) for p in ("connection","channel") for i,k in enumerate(("init","try","ack","confirm"))])
    labels=[("packet_send",0),("packet_recv",1),("packet_ack",0),("packet_send",1),("packet_recv",0),("packet_ack",1),
            ("timeout_send",0),("timeout_refund",0),("timeout_send",1),("timeout_refund",1),
            ("error_ack_send",0),("error_ack_recv",1),("error_ack_refund",0),
            ("error_ack_send",1),("error_ack_recv",0),("error_ack_refund",1),
            ("packet_send",1),("packet_recv",0),("packet_ack",1)]
    handshake["Transfers"]={"Receipts":rows(labels),"PacketsSettled":3,"TimeoutsSettled":2,"ErrorAcksSettled":2,
        "ClientUpdates":14,"StateMemberships":10,"NonMemberships":4,"VoucherDenom":"ibc/"+"A"*64,"ProductionAuthorized":False,
        **true("ForgedSuccessAckRejected","DuplicateErrorAckConserved","PrematureTimeoutRejected","DuplicateTimeoutConserved",
               "BadPayloadRejected","DuplicateReceiveConserved","DuplicateAckConserved","NativeLedgerConserved","TimeoutTested"),
        "Points":[{"Stage":k,"HeightA":10+i,"HeightB":10+i,"Escrow":str(v),"VoucherSupply":str(v)} for i,(k,v) in enumerate((("initial",0),("received",100),("fully_returned",0)))]}
    ibc={"schema":"inpinity.native-bilateral-client-review.v1","genesis_root":s.ROOT,"test_binary_sha256":h,
         "directions":directions,"handshake":handshake,"separate_os_processes":False,"independent_operators_authenticated":False,
         "production_authorized":False,**true("separate_consensus_engines","packet_relay_completed")}
    unit=10**18
    reports=[]
    for i,height in enumerate((5,8,10)):
        binary=h if i==0 else "b"*64
        reports.append({"GenesisPin":h,"NodeID":"node","ValidatorAddress":"validator","Role":"source-v1" if i==0 else "successor-v2",
                        "BinarySHA256":binary,"PID":i+1,"Height":height,"SigningHeight":height,"DoneHeight":0 if i==0 else 6,
                        "AppHash":h,"Versions":{"inpinity_monetary":1 if i==0 else 2,"bank":4},
                        "Point":{"GenesisRoot":s.ROOT,"MonetaryMembershipsVerified":3},
                        "Settlement":{"Height":height,"Gross":str(100*unit*height),"Net":str(90*unit*height),
                                      "ActualSupply":str(90*unit*height),"RegularBurned":str(10*unit*height),
                                      "ExternalBurned":"0","RarityReserve":str(2*unit*height)}})
    m={"schema":"inpinity.regular-native-upgrade-review.v1","source_binary_sha256":h,"successor_binary_sha256":"b"*64,
       "reports":reports,"go_overlay_used":False,"automatic_upgrade_authorized":False,"independent_operators_authenticated":False,
       "production_authorized":False,**true("actual_cometbft","controlled_source_stop")}
    return dict(registry=r,ibc=ibc,migration=m)

def process_fixture(reference):
    p=packet_fixture([s.SOURCE,s.DEST])
    p["genesis_root"]=s.ROOT
    for i,d in enumerate(p["directions"]):
        d.update(SourceHeight=2,DestinationHeight=5,MembershipsVerified=3,
                 CreateTx=f"{100+i*2:064x}",UpdateTx=f"{101+i*2:064x}",
                 SourceAppHash="a"*64,DestinationAppHash="b"*64,
                 InvalidUpdateRejected=True,CommittedClientProofVerified=True)
    h=p["handshake"];t=h["Transfers"];ref=reference["handshake"]
    h.update({k:v for k,v in ref.items() if k!="Transfers"})
    h.update(ClientConsensusMemberships=16,MonetaryMemberships=12,NativeLedgerConserved=True,InitialSendSequencesVerified=True)
    t.update({k:v for k,v in ref["Transfers"].items() if k not in ("Receipts","Points")})
    t.update(ClientConsensusMemberships=28,BalanceProofs=216,MonetaryMemberships=216,DenomTraceVerified=True,ErrorAckTested=True)
    t["Points"]=[{"Stage":"initial" if i==0 else "fully_returned" if i==35 else "fixture",
                  "HeightA":10+i,"HeightB":10+i,"Escrow":"0","VoucherSupply":"0","Pending":"0"} for i in range(36)]
    p["broadcast_interruptions"]=[{"Phase":phase,"Network":row["Network"],"TxSHA256":row["TxSHA256"],
        "WorkerPID":4+i,"ExitCode":71+i,"Height":row["Height"],"InclusionVerified":True,"ResultVerified":True,"AutomaticRetry":False}
        for i,(phase,row) in enumerate(zip(("before","after"),t["Receipts"][1:3]))]
    with tempfile.TemporaryDirectory() as tmp:
        root=Path(tmp);db=root/"journal.sqlite";report=root/"report.json"
        report.write_text(json.dumps(p))
        profile,receipts,artifacts=ri.read_report(report,ri.hash_bytes(report.read_bytes()))
        head=fj.run(db,{"operation":"init","expected":"","profile":profile})["head"]
        for receipt,artifact in zip(receipts,artifacts):
            row=ri.decode_observation(profile,receipt,artifact)
            if row["action"]!="send":
                head=fj.run(db,{"operation":"prepare","expected":head,"packet":row["packet"],
                    "action":"prepare_"+row["action"].split("_")[0],"tx_sha256":row["evidence"]["tx_sha256"]})["head"]
            head=fj.run(db,{"operation":"observe","expected":head,"receipt":receipt,"artifact":artifact})["head"]
        t["PreparedJournal"]=fj.run(db,{"operation":"finish","expected":head})
    return p

class CertificateTest(unittest.TestCase):
    def build(self,doc,revision="a"*40):
        return s.build({k:json.dumps(v).encode() for k,v in doc.items()},revision,"123","1")
    def test_pins_and_no_authorization(self):
        doc=fixture();r=self.build(doc)
        self.assertEqual(r,self.build(doc))
        self.assertEqual(r["certificate_sha256"],s.digest(r["body"]))
        self.assertNotEqual(r["certificate_sha256"],self.build(doc,"b"*40)["certificate_sha256"])
        for k in ("production_authorized","release_ready","all_ci_passed","raw_proofs_reverified","ci_execution_authenticated","runtime_coverage_verified"):
            self.assertIs(r["body"][k],False)
        doc["ibc"]["test_binary_sha256"]="c"*64
        self.assertNotEqual(r["certificate_sha256"],self.build(doc)["certificate_sha256"])
    def test_loopback_transport_scope(self):
        doc=fixture()
        previous=self.build(doc)
        doc["ibc"].update(relay_transport="loopback_http_jsonrpc",public_rpc_enabled=False,external_relayer=False)
        out=self.build(doc)
        self.assertNotEqual(previous["certificate_sha256"],out["certificate_sha256"])
        self.assertEqual(out["body"]["observations"]["ibc"]["relay_transport"],"loopback_http_jsonrpc")
        self.assertFalse(out["body"]["production_authorized"])
        for key,value in (("relay_transport","external"),("public_rpc_enabled",True),("external_relayer",True)):
            bad=copy.deepcopy(doc)
            bad["ibc"][key]=value
            with self.assertRaises(ValueError):self.build(bad)
        del doc["ibc"]["external_relayer"]
        with self.assertRaises(ValueError):self.build(doc)

    def test_process_journal_binding(self):
        doc=fixture()
        legacy=self.build(doc)
        doc["process"]=process_fixture(doc["ibc"])
        cert=self.build(doc);review=cert["body"]["observations"]["process"]
        self.assertNotEqual(cert["certificate_sha256"],legacy["certificate_sha256"])
        self.assertEqual(cert,self.build(doc))
        self.assertEqual(review["prepared_records"],31)
        self.assertEqual(review["interruption_receipts_bound"],2)
        self.assertTrue(review["intent_binding_reviewed"])
        self.assertFalse(review["independent_proof_verification"] or cert["body"]["production_authorized"])
        for change in (
            lambda p:p["broadcast_interruptions"][1].update(AutomaticRetry=True),
            lambda p:p["broadcast_interruptions"][0].update(TxSHA256="c"*64),
            lambda p:p["handshake"]["Transfers"]["Points"][3].update(Escrow="1"),
            lambda p:p["handshake"]["Transfers"]["PreparedJournal"].update(head="c"*64),
            lambda p:p["handshake"]["Transfers"]["PreparedJournal"].update(archive_sha256="c"*64),
            lambda p:p.update(external_relayer=True)):
            bad=copy.deepcopy(doc);change(bad["process"])
            with self.assertRaises(ValueError):self.build(bad)

    def test_invalid_inputs(self):
        for mutate in (
            lambda d:d["registry"]["Coverage"].update(Pending=0),
            lambda d:d["ibc"]["handshake"]["Transfers"].update(ErrorAcksSettled=1),
            lambda d:d["ibc"]["handshake"]["Transfers"]["Points"][1].update(Escrow="0"),
            lambda d:d["ibc"]["handshake"]["Receipts"][0].update(Network="other"),
            lambda d:d["ibc"]["handshake"]["Transfers"]["Receipts"][1].update(TxSHA256=d["ibc"]["handshake"]["Transfers"]["Receipts"][0]["TxSHA256"]),
            lambda d:d["migration"]["reports"][1]["Versions"].update(bank=5),
            lambda d:d["migration"]["reports"][2]["Settlement"].update(Net="0"),
            lambda d:d["ibc"].update(production_authorized=True)):
            doc=fixture();mutate(doc)
            with self.assertRaises(ValueError):self.build(doc)
        with self.assertRaisesRegex(ValueError,"duplicate"):
            s.decode(b'{"x":1,"x":2}')
