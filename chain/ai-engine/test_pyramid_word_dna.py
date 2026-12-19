import json
import sqlite3
import unittest

from knowledge import pyramid_word_dna as wd, word_dna
from pyramid_language import commitment


class PyramidWordDnaTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,word,normalized,payload)")
        self.db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','credit')")
        entry=dict(word="Japan",pos="name",senses=[dict(glosses=["Land"])],
                   forms=[dict(form="Japans")],etymology_text="source text")
        self.db.execute("INSERT INTO dictionary_entries VALUES('s',1,'Japan','japan',?)",
                        (json.dumps(entry),))
        self.node=dict(source="s",language="de",code="10116114",sample={"slots":[1]},
                       report_sha256="a"*64,index_snapshot="b"*64)
        self.word=dict(word="Japan",entry_lines=[1],letters=[],
                       encoding=dict(system="latin-ordinal",digits="10116114",sum=42))

    def test_existing_dna_commitment(self):
        r=wd.profile(self.db,self.node,self.word,"digest")
        dna=word_dna.build(self.db,"Japan","de",[l for l in wd.nw.LANGUAGES if l!="de"])
        self.assertEqual(r["dna_sha256"],commitment(dna))
        self.assertEqual(r["layer_sha256"],dna["layer_sha256"])
        self.assertEqual(r["source_records"][0]["senses"][0]["glosses"],["Land"])
        self.assertIsNone(r["context_suggestion"])

    def test_source_reference_checks(self):
        for digest in ("wrong",):
            with self.assertRaises(ValueError):
                wd.profile(self.db,self.node,self.word,digest)
        with self.assertRaises(ValueError):
            wd.source_record(self.db,self.node,self.word,2,"digest")
        with self.assertRaises(ValueError):
            wd.source_record(self.db,dict(self.node,code="1234"),self.word,1,"digest")

    def test_source_listed_form(self):
        a=wd.profile(self.db,self.node,self.word,"digest")
        b=dict(word="Japans",language="de",source_records=[])
        links=wd.compare(a,b)
        self.assertEqual(len(links),1)
        self.assertEqual(links[0]["kind"],"listed_form")
        self.assertEqual(links[0]["line"],1)
        self.assertEqual(wd.compare(a,dict(b,word="Jacht")),[])

    def test_translation_not_numeric(self):
        a=dict(word="Haus",language="de",source_records=[dict(source="s",line=1,
            source_sha256="d",senses=[],forms=[],translations=[dict(language="en",word="house",sense="building")])])
        b=dict(word="house",language="en",source_records=[])
        self.assertEqual(wd.compare(a,b)[0]["kind"],"listed_translation")
        self.assertEqual(wd.compare(a,dict(b,language="he")),[])

    def test_bounds(self):
        for lang,word in (("bad","Japan"),("de",""),("de","x"*65),("de","a\nb")):
            with self.assertRaises(ValueError):
                wd.validate(lang,word)
