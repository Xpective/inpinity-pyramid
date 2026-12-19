import json
import tempfile
import unittest
from pathlib import Path
from knowledge import contextual_questions as cq, curiosity, learning_core, links
from pyramid_language import commitment


class ContextQuestionsTests(unittest.TestCase):
    def setUp(self):
        self.core, self.graph = learning_core.Core(), links.Graph()
        self.lesson = dict(id="fixture-a", task="sense", language="de", word="Bank",
                           sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture")
        self.edge = links.edge("de", "Bank", "meaning", "de", "Sitzplatz",
                               "fixture", "example", sentence=self.lesson["sentence"], focus="Bank")

    def test_source_and_gap(self):
        self.graph.append(self.edge)
        result = cq.build(self.core, self.graph)
        self.assertEqual(result["queue"], curiosity.build(self.core, self.graph, 10, 60))
        self.assertEqual(len(result["questions"]), 2)
        for q in result["questions"]:
            self.assertIn("Bank", q["question"])
            self.assertEqual(q["evidence"][0]["source"], "fixture")
        queue = dict(result["queue"])
        self.assertEqual(queue.pop("report_sha256"), commitment(queue))

    def test_review_and_dictionary_label(self):
        self.core.apply(dict(self.lesson, label="a"*64))
        result = cq.build(self.core, self.graph, lambda *args: {"candidates": [
            {"sense": "a"*64, "glosses": ["bench"]}]})
        q = result["questions"][0]
        self.assertIn(self.lesson["sentence"], q["question"])
        self.assertEqual(q["context"]["learned_labels"], [{"text":"bench","resolved":True}])
        self.assertNotIn("a"*64, json.dumps(q["context"]))
        self.assertFalse(cq.build(self.core, self.graph)["questions"][0]["context"]["learned_labels"][0]["resolved"])

    def test_inference(self):
        for subject, predicate, value in (("A","instance_of","B"),("B","subclass_of","C")):
            self.graph.append(links.edge("en",subject,predicate,"en",value,"fixture","example"))
        r = cq.build(self.core, self.graph)
        q = next(q for q in r["questions"] if q["context"].get("rule"))
        self.assertIn("A instance_of C", q["question"])
        self.assertEqual(q["evidence_total"], 2)

    def test_no_mutation(self):
        with tempfile.TemporaryDirectory() as work:
            p = Path(work)/"lessons.sqlite"
            learning_core.transact(p,[self.lesson])
            network=p.with_name("links.sqlite")
            links.load(network,self.edge)
            before=(p.read_bytes(),network.read_bytes())
            r=cq.run(p)
            self.assertFalse(r["learning_mutated"])
            self.assertEqual(before,(p.read_bytes(),network.read_bytes()))

    def test_conflict(self):
        self.core.apply(self.lesson)
        self.core.apply(dict(self.lesson,id="fixture-b",source="other",label="Geldinstitut"))
        r=cq.build(self.core,self.graph)
        q=r["questions"][0]
        self.assertIn("korrigieren",q["question"])
        self.assertEqual(len(q["context"]["learned_labels"]),2)
