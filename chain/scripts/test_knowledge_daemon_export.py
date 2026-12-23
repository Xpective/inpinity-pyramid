import base64
import copy
import unittest

import knowledge_daemon_export as d


class DaemonExportTests(unittest.TestCase):
    def fixture(self):
        net="test-network";root="a"*64;actor="inpi1fixture"
        pub={"WindowEnd":100,"IncludedHeight":101,"RecordSHA256":"b"*64}
        pri={"WindowEnd":100,"IncludedHeight":102,"RecordSHA256":"c"*64}
        b={"Schema":d.PUBLIC,"ChainID":net,"GenesisRoot":root,"ExportHeight":120,
           "LegacyProto":"CgA=","Records":[pub],"HeadSHA256":pub["RecordSHA256"]}
        a={"Schema":d.PRIVATE,"ChainID":net,"GenesisRoot":root,"Authority":actor,"ExportHeight":120,
           "PublicArchive":b,"PublicArchiveSHA256":d.pin(d.PUBLIC,b),
           "Records":[pri],"HeadSHA256":pri["RecordSHA256"]}
        doc={"chain_id":net,"initial_height":"121","app_state":{"ai":{
            "Schema":d.SCHEMA,"Archive":a,"ArchiveSHA256":d.pin(d.PRIVATE,a)}}}
        args=(net,root,actor,[(100,base64.b64encode(d.canonical(pub)).decode())],
              [(100,base64.b64encode(d.canonical(pri)).decode())])
        return doc,args

    def test_exact_record_comparison_and_context(self):
        doc,args=self.fixture()
        result=d.validate(doc,*args)
        self.assertEqual(result["export_height"],120)
        self.assertFalse(result["genesis_import_verified"])
        self.assertFalse(result["production_authorized"])
        for change in (
            lambda x:x.update(initial_height="120"),
            lambda x:x.update(chain_id="other"),
            lambda x:x["app_state"].update(bank={}),
            lambda x:x["app_state"]["ai"].update(ArchiveSHA256="0"*64),
        ):
            bad=copy.deepcopy(doc);change(bad)
            with self.assertRaises(ValueError):d.validate(bad,*args)
        # Even with a recomputed embedded pin, changed record bytes fail.
        bad=copy.deepcopy(doc);w=bad["app_state"]["ai"]
        w["Archive"]["Records"][0]["IncludedHeight"]=103
        w["ArchiveSHA256"]=d.pin(d.PRIVATE,w["Archive"])
        with self.assertRaises(ValueError):d.validate(bad,*args)


if __name__=="__main__":unittest.main()
