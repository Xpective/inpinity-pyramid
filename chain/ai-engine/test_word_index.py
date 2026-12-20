"""Synthetic source assertions only, including the placeholder root."""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest

from dictionaries.registry import Registry
from knowledge import word_coach, word_index as wi


class IndexTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        entry = dict(word="Zug", pos="noun", forms=[dict(form="Züge"), dict(form="Zuges")],
                     etymology_text="Herkunft aus der Testquelle",
                     etymology_templates=[dict(name="root", args={"1":"de","2":"test","3":"*test"})],
                     senses=[dict(glosses=["Verkehrsmittel"], synonyms=[dict(word="Bahn")]),
                             dict(glosses=["Spielhandlung"])],
                     translations=[dict(code="en", word="train")])
        with closing(Registry(self.home/"dictionaries.sqlite")) as registry, registry.db as db:
            db.execute("INSERT INTO dictionary_sources VALUES('src','digest','de','Test')")
            db.execute("INSERT INTO dictionary_entries VALUES('src',1,'Zug','zug',?)",(json.dumps(entry),))
        with closing(sqlite3.connect(self.home/"historical.sqlite")) as db, db:
            db.execute("CREATE TABLE historical_pages(pdf,page,source,text,digest)")
            db.execute("INSERT INTO historical_pages VALUES('a',14,'Band 1','Ein Zug',?)",
                       (hashlib.sha256(b"Ein Zug").hexdigest(),))

    def preview(self):
        r = wi.attach(self.home, word_coach.explain(self.home,"de","Zug","Der Zug kommt."))
        return dict(op="save", word="Zug", language="de", sentence=r["sentence"],
                    id=r["profile_id"], confirm=True)

    def test_reverse_links_and_replay(self):
        q = self.preview()
        self.assertFalse(wi.search(self.home))
        self.assertTrue(wi.process(self.home,q)["added"])
        self.assertFalse(wi.process(self.home,q)["added"])
        for word in ("Zug","ZÜGE","Bahn","*test","train","26217"):
            self.assertEqual(wi.search(self.home, word)[0]["id"],q["id"])
        self.assertFalse(wi.search(self.home,"train","de"))
        saved = wi.process(self.home,dict(op="open",id=q["id"]))["profile"]
        self.assertEqual(saved["lexical"]["historical"][0]["page"],14)
        self.assertEqual(saved["lexical"]["entries"][0]["stem_hint"],"Zug")
        self.assertEqual(len(saved["senses"]),2)
        self.assertEqual(saved["lexical"]["entries"][0]["roots"],["*test"])
        self.assertFalse(wi.search(self.home,"test"))
        self.assertEqual(self.preview(),q)

    def test_stale_and_confirm(self):
        q = self.preview()
        for bad in (dict(q,confirm=1),dict(q,arbitrary="x")):
            with self.assertRaises(ValueError):
                wi.process(self.home,bad)
        wi.process(self.home,q)
        path = self.home/"zug.txt"
        path.write_text("Der Zug kommt.",encoding="utf-8")
        word_coach.index_book(self.home,path,"Neu")
        r = wi.attach(self.home, word_coach.explain(self.home,"de","Zug","Der Zug kommt."))
        self.assertEqual(r["comparison"]["added"]["count"], 1)
        self.assertEqual(r["comparison"]["removed"]["count"], 0)
        other = wi.attach(self.home, word_coach.explain(self.home,"de","Zug","Mein Zug."))
        self.assertIsNone(other["comparison"])
        self.assertEqual(wi.process(self.home,q)["error"],"stale")
        self.assertTrue(wi.process(self.home,self.preview())["added"])
        self.assertEqual(len(wi.search(self.home,"Zug")),2)
        self.assertEqual(wi.process(self.home,dict(op="open",id=q["id"]))["profile"]["books"],[])

    def test_family_cycle_depth_and_reverse_search(self):
        records = [
            dict(word="lese", senses=[dict(form_of=[dict(word="lesen")])]),
            dict(word="lesen", senses=[dict(glosses=["Testdefinition"])],
                 derived=[dict(word="Leser"), dict(word="lese")]),
            dict(word="Leser", senses=[], derived=[dict(word="Leserschaft")])]
        with closing(sqlite3.connect(self.home/"dictionaries.sqlite")) as db, db:
            for n, entry in enumerate(records, 2):
                db.execute("INSERT INTO dictionary_entries VALUES('src',?,?,?,?)",
                           (n, entry["word"], entry["word"].lower(), json.dumps(entry)))
        path = self.home/"lesen.txt"
        path.write_text("Der Leser liest.", encoding="utf-8")
        word_coach.index_book(self.home, path, "Testbuch")
        r = wi.attach(self.home, word_coach.explain(self.home, "de", "lese", "Ich lese."))
        rows = r["lexical"]["family"]["rows"]
        self.assertEqual([(i["word"], i["depth"]) for i in rows], [("lesen",1),("Leser",2)])
        self.assertEqual(rows[0]["definition"]["text"], "Testdefinition")
        self.assertEqual(rows[1]["book"]["source"], "Testbuch")
        self.assertFalse(wi.search(self.home, "Leser"))
        wi.process(self.home, dict(op="save", word="lese", language="de", sentence=r["sentence"],
                                   id=r["profile_id"], confirm=True))
        self.assertEqual(wi.search(self.home,"Leser")[0]["match"], "Indirekter Verweis")
        self.assertFalse(wi.search(self.home,"Leserschaft"))

    def test_limit_and_questions(self):
        entry = dict(word="Test", senses=[], forms=[dict(form="Test"+c) for c in "abcdefghijk"])
        with closing(sqlite3.connect(self.home/"dictionaries.sqlite")) as db, db:
            db.execute("INSERT INTO dictionary_entries VALUES('src',2,'Test','test',?)",(json.dumps(entry),))
        r = wi.attach(self.home, word_coach.explain(self.home, "de", "Test", "Ein Test."))
        self.assertTrue(r["lexical"]["family"]["limited"])
        self.assertEqual(len(r["lexical"]["family"]["rows"]), 8)
        self.assertEqual(len(r["followups"]), 3)

    def test_history_tamper(self):
        with closing(sqlite3.connect(self.home/"historical.sqlite")) as db, db:
            db.execute("UPDATE historical_pages SET text='Zug geändert'")
        r = wi.attach(self.home,word_coach.explain(self.home,"de","Zug","Zug"))
        self.assertTrue(r["index_unavailable"])
        self.assertNotIn("profile_id",r)

    def test_no_dictionary_or_history(self):
        (self.home/"dictionaries.sqlite").unlink()
        (self.home/"historical.sqlite").unlink()
        q = self.preview()
        self.assertTrue(wi.process(self.home,q)["added"])
        with closing(sqlite3.connect(self.home/"word-coach/profiles.sqlite")) as db, db:
            db.execute("UPDATE profiles SET payload='{}'")
        with self.assertRaises(ValueError):
            wi.process(self.home, dict(op="open",id=q["id"]))

    def test_all_studio_languages(self):
        for lang, word in (("de","Frühling"), ("en","rainbow"), ("la","luna"), ("el","νερό"),
                           ("grc","λόγος"), ("he","שלום"), ("ru","река"), ("arc","ܫܠܡܐ"),
                           ("got","𐌲𐌿𐌸"), ("goh","wazzar"), ("gmh","liebe")):
            with self.subTest(language=lang):
                result = wi.attach(self.home, word_coach.explain(self.home,lang,word,word))
                request = dict(op="save",word=word,language=lang,sentence=word,
                               id=result["profile_id"],confirm=True)
                self.assertTrue(wi.process(self.home,request)["added"])
                self.assertEqual(wi.search(self.home,word,lang)[0]["word"],word)

    def test_multi_token_feedback_and_registration(self):
        for word in ("E-Mail", "Goldener Schnitt", "O'Neill", "E Mail"):
            sentence = "Hier steht "+word+"."
            preview = word_coach.explain(self.home,"de",word,sentence)
            self.assertIsNone(preview["local"])
            word_coach.explain(self.home,"de",word,sentence,pin=preview["preview"],experience="Beispiel "+word)
            r = wi.attach(self.home,word_coach.explain(self.home,"de",word,sentence))
            self.assertEqual(r["local"],"Beispiel "+word)
            request = dict(op="save",word=word,language="de",sentence=sentence,
                           id=r["profile_id"],confirm=True)
            self.assertTrue(wi.process(self.home,request)["added"])
            self.assertEqual(wi.search(self.home,word)[0]["word"],word)
        self.assertIsNone(word_coach.explain(self.home,"de","Mail","Hier steht Mail.")["local"])
        for text in ("E-Mail und E-Mail", "Eine E Mail", "Mail"):
            with self.assertRaises(ValueError):
                word_coach.explain(self.home,"de","E-Mail",text)

    def test_contextual_suggestions_are_not_confirmations(self):
        senses = [dict(text="Sitzmöbel aus Holz",examples=[]),dict(text="Kredit für Kunden",examples=[])]
        result = word_coach.contextual_options(senses,{"kredit"},"Bank","Bank und Kredit")
        self.assertEqual(result[0]["cues"],["kredit"])
        self.assertEqual(result[0]["text"],senses[1]["text"])
        self.assertNotIn("cues",senses[1])
        self.assertFalse(wi.search(self.home))
