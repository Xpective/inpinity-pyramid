import tempfile
import unittest
from contextlib import closing
from pathlib import Path

from dictionaries.registry import Registry
from knowledge import numeric_index as ni, pyramid_decoder as dec
from pyramid_language import commitment


class DecoderTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home=Path(tmp.name)
        reg=Registry(self.home/"dictionaries.sqlite")
        with reg.db:
            reg.db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)",("a","a"*64,"de","fixture"))
            reg.db.executemany("INSERT INTO dictionary_entries VALUES(?,?,?,?,?)",
                [("a",1,"Halo","halo","{}"),("a",2,"Halo","halo","{}"),
                 ("a",3,"a","a","{}"),("a",4,"b","b","{}")])
        reg.close()
        ni.run(self.home,"build","de")

    def report(self,slots=None,mode="hybrid"):
        with closing(ni.readonly(self.home/"dictionaries.sqlite")) as d, \
             closing(ni.readonly(self.home/"numeric-index"/"index.sqlite")) as i:
            return dec.build(d,i,"831515999","117233999",slots or [1,2,3,4,5,6],mode,["de","he"],3)

    def test_halo_and_sources(self):
        r=self.report()
        g=r["groups"][0]
        self.assertEqual(g["directions"][0]["matched_codes"],1)
        hit=g["directions"][0]["results"][0]
        self.assertEqual(hit["code"],"811215")
        self.assertEqual(hit["words"][0]["entry_lines"],[1,2])
        self.assertEqual(hit["sample"]["sources"],["pi","phi","pi","phi","pi","pi"])
        self.assertEqual([x["value"] for x in hit["words"][0]["letters"]],[8,1,12,15])
        self.assertFalse(r["groups"][1]["available"])
        self.assertEqual(r["candidate_codes_per_direction"],64)
        self.assertFalse(r["semantic_evidence"])

    def test_reverse_and_pure_modes(self):
        r=self.report([6,5,4,3,2,1])
        self.assertEqual(r["groups"][0]["directions"][1]["results"][0]["sample"]["slots"],[1,2,3,4,5,6])
        for mode in ("pi","phi"):
            r=self.report(mode=mode)
            self.assertEqual(r["candidate_codes_per_direction"],1)
            self.assertEqual(r["groups"][0]["directions"][0]["matched_codes"],0)

    def test_bounds_and_equal_digits(self):
        self.assertEqual(dec.candidates("1111","1111",[1,2,3,4],"hybrid"),["1111"])
        with self.assertRaises(ValueError):
            dec.candidates("1"*13,"2"*13,list(range(1,14)),"hybrid")
        self.assertEqual(len(dec.candidates("1"*12,"2"*12,list(range(1,13)),"hybrid")),4096)
        for slots in ([],[1,1],[0],[10],[True]):
            with self.assertRaises(ValueError):
                dec.validate(slots,3,"hybrid",["de"])
        for raw in ("","01","1,-2","1, 2","1,2,"):
            with self.assertRaises(ValueError):
                dec.parse_slots(raw)
        self.assertEqual(dec.parse_slots("75,92,111,132,155,180"),[75,92,111,132,155,180])

    def test_readonly_and_commitment(self):
        paths=[self.home/"dictionaries.sqlite",self.home/"numeric-index"/"index.sqlite"]
        before=[p.read_bytes() for p in paths]
        r=self.report()
        self.assertEqual(before,[p.read_bytes() for p in paths])
        self.assertEqual(r["report_sha256"],commitment({k:v for k,v in r.items() if k!="report_sha256"}))
        self.assertFalse(r["learning_mutated"])
        self.assertFalse(r["reward_reserved"])
