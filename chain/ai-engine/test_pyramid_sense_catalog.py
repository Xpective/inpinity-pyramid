import json
import sqlite3
import unittest
from knowledge import pyramid_sense_catalog as sc
from pyramid_language import commitment
from linguistics.numeral_systems import encode
from dictionaries.normalization import normalize


class SenseCatalogTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,word,normalized,payload)")
        self.db.execute("INSERT INTO dictionary_sources VALUES('s',?,'de','fixture')",("a"*64,))
        self.entry=dict(word="Bank",pos="noun",senses=[
            dict(glosses=["financial institution"]),dict(glosses=["bench"]),
            dict(glosses=[" Bench "]),dict(glosses=["x"*500])])
        self.db.execute("INSERT INTO dictionary_entries VALUES('s',1,'Bank','bank',?)",
                        (json.dumps(self.entry),))
        self.pi=self.phi="211411999"
        self.report=dict(language="de",source="s",source_sha256="a"*64,
            report_sha256="b"*64,index_snapshot="c"*64,after_code="",rows=3,slots=9,
            prefix_sha256=commitment([self.pi,self.phi]),matched_codes=1,
            results=[dict(code="211411",sample=dict(target="211411",slots=list(range(1,7)),
                sources=["pi"]*6),words=[dict(word="Bank",entry_lines=[1],letters=[],
                encoding=dict(system="latin-ordinal",digits="211411",sum=28))])])

    def build(self):
        return sc.catalog(self.db,[self.report],self.pi,self.phi,3)

    def test_distinct_complete_glosses(self):
        r=self.build()
        self.assertEqual(r,self.build())
        self.assertEqual(r["examined_words"],1)
        self.assertEqual(r["matching_words"],1)
        i=r["items"][0]
        self.assertEqual(i["sense_count"],4)
        self.assertEqual(i["distinct_complete_excerpt_count"],2)
        self.assertEqual([x["index"] for x in i["examples"]],[0,1])
        self.assertEqual(i["sample"]["slots"],list(range(1,7)))

    def test_single_gloss_is_not_match(self):
        self.entry["senses"]=[dict(glosses=["bench"]),dict(glosses=[" BENCH "])]
        self.db.execute("UPDATE dictionary_entries SET payload=?",(json.dumps(self.entry),))
        self.assertEqual(self.build()["matching_words"],0)

    def test_invalid_path_or_source(self):
        self.report["results"][0]["sample"]["sources"][0]="invalid"
        with self.assertRaises(ValueError):
            self.build()
        self.report["results"][0]["sample"]["sources"][0]="pi"
        self.report["source_sha256"]="f"*64
        with self.assertRaises(ValueError):
            self.build()

    def test_additive_script_catalog_real_encoder_shape(self):
        for language,system,word in (("grc","gr","λόγος"),("he","he","שלום")):
            with self.subTest(language=language):
                enc=encode(word,system)
                self.assertNotIn("system",enc)
                code=enc["digits"]
                board=code.ljust(16,"9")
                entry=dict(word=word,pos="noun",senses=[dict(glosses=["first"]),dict(glosses=["second"])])
                self.db.execute("UPDATE dictionary_sources SET language=?",(language,))
                self.db.execute("UPDATE dictionary_entries SET word=?,normalized=?,payload=?",
                                (word,normalize(word),json.dumps(entry)))
                report=dict(self.report,language=language,rows=4,slots=16,
                    prefix_sha256=commitment([board,board]),results=[
                        dict(code=code,sample=dict(target=code,slots=list(range(1,len(code)+1)),
                            sources=["pi"]*len(code)),words=[dict(word=word,entry_lines=[1],
                            letters=[],encoding=enc)])])
                before=commitment(report)
                result=sc.catalog(self.db,[report],board,board,4)
                self.assertEqual(result["matching_words"],1)
                self.assertEqual(result["items"][0]["word"],word)
                self.assertEqual(result["items"][0]["distinct_complete_excerpt_count"],2)
                self.assertEqual(commitment(report),before)

    def test_empty_and_duplicate(self):
        self.assertEqual(sc.catalog(self.db,[],self.pi,self.phi,3)["items"],[])
        with self.assertRaises(ValueError):
            sc.catalog(self.db,[self.report,self.report],self.pi,self.phi,3)
