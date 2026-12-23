import base64
import copy
import unittest

from block_evidence import ROOT
import knowledge_daemon_export as d
import knowledge_daemon_successor as s


class ColdSuccessorTests(unittest.TestCase):
    def fixture(self):
        net="inpinity-knowledge-"+"1"*12;actor="inpi1fixture"
        pub={"WindowEnd":100,"IncludedHeight":101,"RecordSHA256":"b"*64}
        pri={"WindowEnd":100,"IncludedHeight":102,"RecordSHA256":"c"*64}
        b={"Schema":d.PUBLIC,"ChainID":net,"GenesisRoot":ROOT,"ExportHeight":120,
           "LegacyProto":"CgA=","Records":[pub],"HeadSHA256":pub["RecordSHA256"]}
        a={"Schema":d.PRIVATE,"ChainID":net,"GenesisRoot":ROOT,"Authority":actor,"ExportHeight":120,
           "PublicArchive":b,"PublicArchiveSHA256":d.pin(d.PUBLIC,b),
           "Records":[pri],"HeadSHA256":pri["RecordSHA256"]}
        state={k:{} for k in s.REQUIRED}
        state["ai"]={"Schema":d.SCHEMA,"Archive":a,"ArchiveSHA256":d.pin(d.PRIVATE,a)}
        doc={"chain_id":net,"initial_height":"121","app_state":state}
        args=(net,actor,[(100,base64.b64encode(d.canonical(pub)).decode())],
              [(100,base64.b64encode(d.canonical(pri)).decode())])
        return doc,args

    def test_explicit_safe_height_and_state_preservation(self):
        doc,args=self.fixture();original=copy.deepcopy(doc)
        for heights,start,gap in (([120]*4,121,[]),([120,121,120,121],122,[121]),
                                  ([120,122,121,120],123,[121,122])):
            fresh,report=s.plan(doc,*args,heights)
            self.assertEqual(fresh["initial_height"],str(start))
            self.assertEqual(fresh["app_state"],doc["app_state"])
            self.assertEqual(doc,original)
            self.assertEqual(report["skipped_heights"],gap)
            self.assertGreater(start,max(heights))
            self.assertFalse(report["signed_history_continuity_verified"])
            self.assertTrue(report["fresh_consensus_anchor_required"])
            self.assertFalse(report["genesis_import_verified"])
        for heights in ([120]*3,[120,120,120,123],[0,120,120,120],[True,120,120,120]):
            with self.assertRaises(ValueError):s.plan(doc,*args,heights)

    def test_wrong_network_or_missing_module(self):
        doc,args=self.fixture()
        with self.assertRaises(ValueError):s.plan(doc,"production",*args[1:],[120]*4)
        del doc["app_state"]["bank"]
        with self.assertRaises(ValueError):s.plan(doc,*args,[120]*4)


if __name__=="__main__":unittest.main()
