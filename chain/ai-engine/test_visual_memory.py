import tempfile
import unittest

from knowledge.visual_memory import process, rotations


class VisualMemoryTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.call = lambda **data: process(folder.name, data)
        self.mask = ("1"*16 + "0"*16)*32

    def observe(self, key="a", **kwargs):
        data = dict(op="observe", id=key*64, mask=self.mask,
                    vector=[80, 30, 60, 255]*16, template="Rechteck")
        return self.call(**{**data, **kwargs})

    def review(self, image, verdict="correct", word="Buch", **kwargs):
        data = dict(op="review", id=image["id"], revision=image["revision"],
                    language="de", word=word, verdict=verdict, confirm=True, note="Zwei Seiten")
        return self.call(**{**data, **kwargs})

    def test_persistence_rotation_and_retraction(self):
        a = self.observe()
        self.assertEqual(a["suggestion"]["reason"], "template")
        self.assertFalse(self.observe()["changed"])
        saved = self.review(a)
        self.assertFalse(self.review(saved)["changed"])
        self.assertEqual(self.review(a)["error"], "stale")
        self.assertEqual(self.observe()["stats"]["steps"], 1)
        lookup = lambda lang: self.call(op="word", language=lang, word="Buch")["examples"]
        models = lambda: self.call(op="motif", word="Buch", language="de")["models"]
        self.assertEqual(models()[0]["mask"], self.mask)
        self.assertFalse(lookup("en"))
        self.assertEqual(lookup("de")[0]["note"], "Zwei Seiten")
        b = self.observe("b", mask=format(list(rotations(self.mask))[1], "01024b"))
        self.assertEqual(b["suggestion"]["word"], "Buch")
        rejected = self.review(saved, "no", "")
        self.assertFalse(lookup("de"))
        self.assertFalse(models())
        self.assertEqual(self.review(b, "yes", "")["error"], "stale")
        self.assertEqual(self.observe()["suggestion"]["reason"], "no")
        fixed = self.review(rejected, word="Heft")
        self.assertEqual(self.observe("c")["suggestion"]["word"], "Heft")
        result = self.call(op="forget", id=fixed["id"], revision=fixed["revision"], confirm=True)
        self.assertEqual(result["stats"]["steps"], 0)
        self.assertEqual(self.observe("c")["suggestion"]["reason"], "template")

    def test_competing_labels_partial_and_yes(self):
        first = self.review(self.observe(), "yes", "")
        self.review(self.observe("b"))
        self.assertEqual(self.observe("c")["suggestion"]["reason"], "ambiguous")
        partial = self.review(first, "partial", "")
        self.assertEqual(partial["stats"]["partial"], 1)
        self.assertEqual(self.observe("c")["suggestion"]["word"], "Buch")

    def test_colour_is_separate(self):
        plain = dict(mask=None, template=None)
        a = self.observe(**plain)
        self.assertEqual(a["suggestion"]["reason"], "unknown")
        with self.assertRaises(ValueError):
            self.review(a, "yes", "")
        self.review(a)
        self.assertEqual(self.observe("b", **plain)["suggestion"]["reason"], "color")
        self.assertEqual(self.observe("c")["suggestion"]["reason"], "template")

    def test_invalid_inputs(self):
        for data in [dict(mask="0"*1024), dict(vector=[False]*64), dict(id="../bad"),
                     dict(template="Unbekannt"), dict(vector=[0]*64)]:
            with self.assertRaises(ValueError):
                self.observe(**data)
        a = self.observe()
        for data in [dict(confirm=1), dict(note="a\nb"), dict(language="xx"), dict(word=" ")]:
            with self.assertRaises(ValueError):
                self.review(a, **data)
        self.assertEqual(self.observe(mask="1"*1024)["error"], "descriptor_changed")
        self.assertEqual(self.observe()["stats"]["steps"], 0)
