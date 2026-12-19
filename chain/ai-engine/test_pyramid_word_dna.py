import json
import sqlite3
import unittest

from knowledge import pyramid_word_dna as wd, word_dna
from pyramid_language import commitment
from linguistics.numeral_systems import encode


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

    def test_readable_layers(self):
        r=wd.profile(self.db,self.node,self.word,"digest")
        v=r["layer_view"]
        self.assertEqual(set(v),set(r["layer_sha256"]))
        self.assertEqual(v["senses"]["items"][0]["text"],"Land")
        self.assertEqual(v["senses"]["items"][0]["line"],1)
        self.assertTrue(any("Japans" in x["text"] for x in v["morphology"]["items"]))
        self.assertEqual(v["roots"]["items"][0]["text"],"source text")
        self.assertEqual(v["phonetics"]["items"],[])
        self.assertIn("Keine Aussprache",v["phonetics"]["summary"])
        self.assertIn("keine Behauptung",v["review"]["summary"])
        self.assertIn("Kein Beispielsatz",v["context"]["summary"])
        self.assertIn("10 + 1 + 16 + 1 + 14 = 42",v["numeric"]["items"][0]["text"])
        self.assertEqual(v["numeric"]["items"][1]["text"],"10116114")

    def test_readable_source_details_and_limits(self):
        row=dict(word="Japan",pos="name",senses=[dict(glosses=["x"*500]*8,
                 examples=[dict(text="source example")])],sounds=[dict(ipa="/test/")],
                 translations=[dict(code="en",word="Japan",sense="country")])
        self.db.execute("UPDATE dictionary_entries SET payload=?",(json.dumps(row),))
        r=wd.profile(self.db,self.node,self.word,"digest")["layer_view"]
        self.assertTrue(r["senses"]["truncated"])
        self.assertEqual(r["senses"]["item_count"],9)
        self.assertEqual(len(r["senses"]["items"]),6)
        self.assertTrue(r["senses"]["items"][0]["text"].endswith(" …"))
        self.assertEqual(r["phonetics"]["items"][0]["text"],"/test/")
        self.assertEqual(r["relations"]["items"][0]["text"],"Japan · country")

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

    def test_additive_archived_profiles_preserve_original_encoding(self):
        for language,system,spelling,caption in (
                ("grc","gr","λόγος","Griechische Isopsephie"),
                ("he","he","שלום","Hebräische Gematria")):
            with self.subTest(language=language):
                enc=encode(spelling,system)
                self.assertNotIn("system",enc)
                entry=dict(word=spelling,pos="noun",senses=[dict(glosses=["fixture meaning"])])
                self.db.execute("UPDATE dictionary_sources SET language=?",(language,))
                from dictionaries.normalization import normalize
                self.db.execute("UPDATE dictionary_entries SET word=?,normalized=?,payload=?",
                                (spelling,normalize(spelling),json.dumps(entry)))
                node=dict(self.node,language=language,code=enc["digits"])
                word=dict(self.word,word=spelling,encoding=enc)
                before=commitment(word)
                profile=wd.profile(self.db,node,word,"digest")
                self.assertEqual(profile["encoding"],enc)
                self.assertNotIn("system",profile["encoding"])
                self.assertIn(caption,profile["layer_view"]["numeric"]["summary"])
                self.assertEqual(profile["source_records"][0]["word"],spelling)
                self.assertEqual(commitment(word),before)

    def test_archived_encoding_rejects_wrong_system_or_values(self):
        for change in (dict(system="gr"),dict(sum=41),dict(digits="999"),dict(values=[42])):
            word=dict(self.word,encoding=dict(self.word["encoding"],**change))
            with self.assertRaises(ValueError):
                wd.source_record(self.db,self.node,word,1,"digest")
        word=dict(self.word,encoding=dict(sum=42,digits="10116114"))
        with self.assertRaises(ValueError):
            wd.source_record(self.db,self.node,word,1,"digest")

    def test_bounds(self):
        for lang,word in (("bad","Japan"),("de",""),("de","x"*65),("de","a\nb")):
            with self.assertRaises(ValueError):
                wd.validate(lang,word)
