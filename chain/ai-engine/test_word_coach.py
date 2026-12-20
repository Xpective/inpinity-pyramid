"""Private temporary stores only. No operator data or remote requests."""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

from knowledge import word_coach as wc, learning_core


class CoachTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.home = Path(work.name)
        self.main = self.home / "learning-core/lessons.sqlite"
        self.sentence = "Die Maus bewegt den Zeiger."

    def ask(self, sentence=None, **kw):
        return wc.explain(self.home, "de", "Maus", sentence or self.sentence, **kw)

    def test_readable_multilingual_dictionary(self):
        with closing(sqlite3.connect(self.home/"dictionaries.sqlite")) as db, db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            db.executemany("INSERT INTO dictionary_sources VALUES(?,?,?,?)",
                           [("de-source","digest","de","credit"),("en-source","digest2","en","credit2")])
            row=dict(word="Maus",pos="noun",forms=[dict(form="Mäuse")],
                     sounds=[dict(ipa="/maʊs/")],etymology_text="Old German",
                     senses=[dict(glosses=["Tier"],examples=[dict(text="Die Maus frisst.")])],
                     translations=[dict(code="en",word="mouse",sense="animal")])
            db.execute("INSERT INTO dictionary_entries VALUES('de-source',1,'maus',?)",(json.dumps(row),))
            db.execute("INSERT INTO dictionary_entries VALUES('en-source',1,'mouse',?)",
                       (json.dumps(dict(word="mouse",senses=[dict(glosses=["small rodent"])])),))
        r=self.ask("Maus")
        self.assertTrue(r["word_only"])
        self.assertEqual(r["options"][0]["text"],"Tier")
        sid = r["options"][0]["id"]
        self.assertEqual(wc.resolve_sense(self.home,"de","Maus","sense:"+sid)["glosses"], ["Tier"])
        self.assertIsNone(wc.resolve_sense(self.home,"de","Maus","f"*64))
        self.assertIsNone(wc.resolve_sense(self.home,"en","mouse",sid))
        self.assertEqual(r["options"][0]["examples"],["Die Maus frisst."])
        self.assertEqual(r["dictionary_data"]["entries"][0]["forms"],["Mäuse"])
        self.assertEqual(r["dictionary_data"]["translations"][0]["definitions"][0]["text"],"small rodent")
        self.assertEqual(r["dictionary_data"]["translations"][0]["definitions"][0]["origin"]["language"],"en")
        self.ask("Maus",pin=r["preview"],choice=r["options"][0]["id"])
        self.assertEqual(self.ask("Maus")["local"],"Tier")
        self.assertIsNone(self.ask()["local"])
        self.assertFalse(self.main.exists())

    def test_word_only_personal_note(self):
        r=self.ask("Maus")
        self.assertEqual(r["dictionary_data"]["status"],"not_installed")
        self.ask("Maus",pin=r["preview"],experience="Kleines Nagetier")
        self.assertEqual(self.ask("Maus")["local"],"Kleines Nagetier")
        self.assertIsNone(self.ask()["local"])

    def test_numeric_only(self):
        first = self.ask()
        self.assertTrue(first["measurement"]["added"])
        self.assertFalse(self.ask()["measurement"]["added"])
        self.assertEqual(self.ask()["preview"], first["preview"])
        self.assertIsNone(first["learned"])
        self.assertTrue(first["question"])
        self.assertFalse(self.main.exists())
        self.assertFalse((self.home/"word-coach/experience.sqlite").exists())

    def test_hebrew_shortcut_asks_for_missing_cue(self):
        def ask(sentence, **fields):
            return wc.explain(self.home,"he","קשה",sentence,**fields)
        sentence = "האבן קשה מאוד."
        ask(sentence,pin=ask(sentence)["preview"],experience="hart")
        result = ask("האבן קשה להרמה.")
        self.assertIn("להרמה",result["question"])
        self.assertEqual(result["personal_reason"],"context")
        self.assertFalse(result["learning_mutated"])

    def test_hebrew(self):
        r = wc.explain(self.home, "he", "קשה", "זה קשה")
        self.assertEqual(r["measurement"]["digits"], "1003005")
        self.assertFalse(r["source_verified"])

    def test_unencoded(self):
        r = wc.explain(self.home,"de","Öl","Das Öl ist teuer.")
        self.assertIsNone(r["measurement"])
        self.assertTrue(r["question"])

    def test_recall_transfer_and_correction(self):
        pre = self.ask()
        r = self.ask(pin=pre["preview"], experience="Eingabegerät")
        self.assertTrue(r["experience_changed"])
        self.assertEqual(self.ask()["local"], "Eingabegerät")
        self.assertEqual(self.ask()["personal_reason"], "recall")
        new = self.ask("Eine Maus bewegt deinen Zeiger.")
        self.assertEqual(new["personal_reason"], "context")
        self.assertTrue(new["question"])
        self.assertIsNone(self.ask("Die Maus frisst Käse.")["local"])
        with self.assertRaises(ValueError):
            self.ask(pin=pre["preview"], experience="Eingabegerät")
        updated = self.ask(pin=self.ask()["preview"], experience="Computermaus")
        self.assertEqual(updated["local"], "Computermaus")
        self.assertEqual(updated["experience_count"], 2)
        self.assertFalse(self.main.exists())

    def test_dictionary_and_conflict(self):
        with closing(sqlite3.connect(self.home/"dictionaries.sqlite")) as db, db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','credit')")
            row = dict(word="Maus", senses=[dict(glosses=["Tier"]),dict(glosses=["Eingabegerät"])])
            db.execute("INSERT INTO dictionary_entries VALUES('s',1,'maus',?)", (json.dumps(row),))
        a, b = self.ask()["options"]
        item = dict(id="example",task="sense",language="de",word="Maus",
                    sentence=self.sentence,source="fixture",label=a["id"])
        core = learning_core.transact(self.main,[item])[0]
        self.assertEqual(self.ask()["learned"],"Tier")
        r = self.ask(pin=self.ask()["preview"], choice=b["id"])
        self.assertTrue(r["conflict"])
        self.assertTrue(r["question"])
        self.assertEqual(self.ask()["local"], "Eingabegerät")
        self.assertEqual(learning_core.transact(self.main)[0].head,core.head)

    def test_bad_confirmation(self):
        pin = self.ask()["preview"]
        for kw in [dict(experience="test"), dict(pin=pin,choice="a"*64),
                   dict(pin=pin,experience="x"*121),dict(pin=pin,choice="b",experience="c")]:
            with self.assertRaises(ValueError):
                self.ask(**kw)
        with self.assertRaises(ValueError):
            self.ask("Eine Maus rennt.", pin=pin, experience="Tier")
        self.assertEqual(self.ask()["experience_count"],0)

    def test_local_reading_review_and_confirmation(self):
        path = self.home/"band.txt"
        path.write_text("Maus und Maus. Die Maus ist ein Tier. Die Maus ist ein Tier. "
                        "Die Maus verbindet Tier und Computer.", encoding="utf-8")
        wc.index_book(self.home, path, "Handbuch")
        with closing(sqlite3.connect(self.home/"dictionaries.sqlite")) as db, db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            db.execute("INSERT INTO dictionary_sources VALUES('src','digest','de','Test')")
            entry = dict(word="Maus", pos="noun", senses=[dict(glosses=["Tier"]),dict(glosses=["Computer"])])
            db.execute("INSERT INTO dictionary_entries VALUES('src',1,'maus',?)", (json.dumps(entry),))
        r = self.ask("Maus")
        example = r["reading_review"]["examples"][0]
        self.assertEqual(example["sentence"], "Die Maus ist ein Tier.")
        self.assertEqual(example["sense"], "Tier")
        self.assertEqual(example["cues"], ["tier"])
        self.assertEqual(r["experience_count"], 0)
        check = self.ask(example["sentence"])
        other = check["reading_review"]["examples"][0]
        self.assertTrue(other["ambiguous"])
        self.assertIsNone(other["sense"])
        self.assertFalse(check["learning_mutated"])
        self.ask(example["sentence"], pin=check["preview"], choice=example["book_id"])
        self.assertIn("Handbuch", self.ask(example["sentence"])["local"])

    def test_expression_and_window(self):
        path = self.home/"band.txt"
        path.write_text("Ein Goldener Schnitt in der Kunst.\n" * 130, encoding="utf-8")
        wc.index_book(self.home, path, "Kunst")
        r = wc.explain(self.home, "de", "Goldener Schnitt", "Goldener Schnitt")
        review = r["reading_review"]
        self.assertTrue(review["limited"])
        self.assertEqual(review["examined"], 128)
        self.assertEqual(len(review["examples"]), 1)
        self.assertEqual(len(r["books"]), 8)

    def test_two_books_and_stale_preview(self):
        pre = self.ask()
        for i, body in enumerate(("Die Maus ist ein Säugetier.", "Ein Eingabegerät ist die Maus.")):
            p = self.home/f"{i}.txt"
            p.write_text(body,encoding="utf-8")
            self.assertTrue(wc.index_book(self.home,p,str(i))["added"])
            self.assertFalse(wc.index_book(self.home,p,str(i))["added"])
        r = self.ask()
        self.assertEqual({k for x in r["books"] for k in x["fields"]},{"Biologie","Informatik"})
        self.assertIsNone(r["learned"])
        with self.assertRaises(ValueError):
            self.ask(pin=pre["preview"],experience="Tier")

    def test_citation_recall_and_removed_source(self):
        path = self.home/"band.md"
        path.write_text("Die Maus bewegt den Zeiger.",encoding="utf-8")
        wc.index_book(self.home, path, "Handbuch")
        r = self.ask()
        self.ask(pin=r["preview"],choice=r["books"][0]["id"])
        self.assertIn("Handbuch, Zeile 1", self.ask()["local"])
        self.assertIsNone(self.ask()["learned"])
        for i in range(10):
            path.write_text("Maus Maus Maus "+str(i), encoding="utf-8")
            wc.index_book(self.home, path, f"Band {i}")
        self.assertEqual(self.ask()["books"][0]["source"], "Handbuch")
        # Give eight stronger-ranked sources the same context to exercise fallback.
        for i in range(8):
            path.write_text(self.sentence + " Maus Maus " + str(i), encoding="utf-8")
            wc.index_book(self.home, path, f"Neu {i}")
        self.assertNotIn("Handbuch", [b["source"] for b in self.ask()["books"]])
        self.assertIn("Handbuch, Zeile 1", self.ask()["local"])
        with closing(wc.store(self.home)) as db, db:
            db.execute("DELETE FROM passages")
        self.assertIsNone(self.ask()["local"])
        self.assertTrue(self.ask()["question"])

    def test_scan_pages_and_rollback(self):
        path = self.home/"pages.jsonl"
        t = "Eine Maus."
        record = dict(scan_page=1,text=t,text_sha256=hashlib.sha256(t.encode()).hexdigest())
        path.write_text(json.dumps(record)+"\n"+json.dumps(record))
        with self.assertRaises(ValueError):
            wc.index_book(self.home,path,"Band")
        self.assertFalse(self.ask()["books"])
        path.write_text(json.dumps(record))
        wc.index_book(self.home,path,"Band")
        self.assertEqual(self.ask()["books"][0]["location"],"Scanseite 1")

    def test_archived_path_optional_and_pinned(self):
        first = self.ask()
        self.assertEqual(first["archive"]["status"],"unavailable")
        self.assertFalse((self.home/"pyramid-discoveries").exists())
        self.assertFalse((self.home/"numeric-index").exists())
        a = dict(status="found",scope="fixture",profile=dict(word="Maus",
                 code="1312119"),source_verified=False,semantic_evidence=False)
        with patch.object(wc,"archived_path",return_value=a):
            second = self.ask()
            self.assertEqual(second["archive"],a)
            self.assertNotEqual(first["preview"],second["preview"])
            with self.assertRaises(ValueError):
                self.ask(pin=first["preview"],experience="Tier")
        self.assertFalse(self.main.exists())
        self.assertFalse((self.home/"word-coach/experience.sqlite").exists())

    def test_archive_lookup_exact_spelling_and_mismatch(self):
        for rel in ("dictionaries.sqlite","numeric-index/index.sqlite","pyramid-discoveries/register.sqlite"):
            p=self.home/rel
            p.parent.mkdir(parents=True,exist_ok=True)
            with closing(sqlite3.connect(p)):
                pass
        fact=dict(digits="1312119",total=54)
        p=dict(word="Maus",language="de",code="1312119",encoding=dict(sum=54),
               letters=[],sample=dict(slots=[1]),report_sha256="a"*64,index_snapshot="b"*64)
        scope=dict(examined_pages=2,saved_pages=2)
        with patch.object(wc.dna,"find",return_value=({},p,scope)):
            r=wc.archived_path(self.home,(("1","1"),"fixture"),"de","Maus",fact)
            self.assertEqual(r["status"],"found")
            self.assertEqual(r["profile"]["sample"],p["sample"])
            self.assertFalse(r["semantic_evidence"])
            with self.assertRaises(ValueError):
                wc.archived_path(self.home,(("1","1"),"fixture"),"de","Maus",dict(fact,total=55))
        with patch.object(wc.dna,"find",return_value=({},dict(p,word="maus"),scope)):
            self.assertEqual(wc.archived_path(self.home,(("1","1"),"fixture"),"de","Maus",fact)["status"],
                             "spelling_differs")
        with patch.object(wc.dna,"find",side_effect=ValueError("word missing or ambiguous in archived code window; use exact spelling")):
            self.assertEqual(wc.archived_path(self.home,(("1","1"),"fixture"),"de","Maus",fact)["status"],
                             "missing_or_ambiguous")
        with patch.object(wc.dna,"find",side_effect=ValueError("archive source digest mismatch")):
            with self.assertRaises(ValueError):
                wc.archived_path(self.home,(("1","1"),"fixture"),"de","Maus",fact)

    def test_followup_does_not_single_out_article(self):
        sentence="Eine Maus bewegt den Zeiger."
        self.ask(sentence,pin=self.ask(sentence)["preview"],experience="Eingabegerät")
        r=self.ask()
        self.assertEqual(r["personal_reason"],"context")
        self.assertTrue(r["question"])
        self.assertNotIn("„die“",r["question"])
        self.assertTrue(any("die" in s["missing"] for s in r["support"]))
        self.assertFalse(r["learning_mutated"])

    def test_archive(self):
        item = dict(word="Ei",code="59",sense_count=2)
        catalog = dict(groups=[dict(items=[item],examined_words=1,examined_pages=1)])
        with patch.object(wc.pyramid_sense_catalog,"run",return_value=catalog):
            r=wc.discover(self.home,"de")
            self.assertTrue(r["items"][0]["added"])
            self.assertFalse(wc.discover(self.home,"de")["items"][0]["added"])
            item["code"]="00"
            with self.assertRaises(ValueError):
                wc.discover(self.home,"de")
