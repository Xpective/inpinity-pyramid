import copy
import json
from pathlib import Path
import tempfile
import unittest

from curriculum import gap_review
from knowledge import genome_v3 as v3
from knowledge.merkle import leaf, parent
from knowledge_genome_v3 import check, run, SNAPSHOT
from learning_cycle import persist
from pyramid_language import commitment


def fixture():
    data = {}
    def digest(k):
        return commitment(data[k])
    data["genome.v1"] = {"kind": "offchain-knowledge-genome", "schema": 1}
    data["genome.v2"] = {"kind": "offchain-knowledge-genome", "schema": 2,
                         "base": data["genome.v1"], "base_genome_sha256": digest("genome.v1"),
                         "learning_merkle": v3.merkle([["graph", "a"]]), "graphs": ["a"], "learning": []}
    for lang in v3.LANGS:
        data["dna."+lang] = dict(kind="word-dna", language=lang, word=lang, layers={"x": 1},
                                 layer_sha256={"x": commitment(1)})
        for version in (1, 2):
            data[f"bridge{version}.{lang}"] = dict(schema=version, language=lang, word=lang,
                                                   dna_sha256=digest("dna."+lang))
    for group in v3.GROUPS:
        data["alignment."+group] = {"group": {"en": group}}
    data["alignment.batch"] = {"reports": [digest("alignment."+g) for g in v3.GROUPS]}
    batch = digest("alignment.batch")
    data["numeric.rows"] = {"batch": batch, "schema": 1}
    data["numeric.paths"] = {"batch": batch, "parent": digest("numeric.rows")}
    data["audit"] = {"batch": batch, "kind": "evidence-audit"}
    data["variants"] = {"audit": digest("audit")}
    data["context"] = {"parent": digest("variants"), "audit": digest("audit"),
                       "scan": {"tasks": []}, "routes": []}
    data["plan"] = gap_review.build(data["context"])
    node = {"kind": "test"}
    data["graph"] = {"context": digest("context"), "plan": digest("plan"),
                     "nodes": {commitment(node): node}, "edges": []}
    return data


class GenomeV3Tests(unittest.TestCase):
    def setUp(self):
        self.data = fixture()
        self.pins = {k: commitment(v) for k, v in self.data.items()}
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.home = Path(temp.name)
        for k, obj in self.data.items():
            persist(self.home / v3.DIRS[k], obj)

    def test_reference_and_recursive_tree(self):
        g = v3.manifest(json.loads(SNAPSHOT.read_text()))
        def tree(items):
            if len(items) == 1:
                return leaf(items[0])
            split = 1 << ((len(items)-1).bit_length()-1)
            return parent(tree(items[:split]), tree(items[split:]))
        self.assertEqual(tree(g["records"]).hex(), g["merkle"]["root"])
        self.assertEqual(g["merkle"]["root"], "71ac1532e06ff204882e9b7658d17109f098414ee6f9ece7633160b6fe2039e8")
        self.assertEqual(len(v3.bundle(g)["proofs"]), 26)

    def test_replay(self):
        a = run(self.home, self.pins)
        b = run(self.home, dict(reversed(list(self.pins.items()))))
        self.assertFalse(a["matched_existing"])
        self.assertTrue(b["matched_existing"])
        self.assertEqual(a["genome_sha256"], b["genome_sha256"])
        self.assertTrue(check(self.home, self.pins, "graph")["verified"])

    def test_embedded_base(self):
        (self.home / "genomes" / (self.pins["genome.v1"]+".json")).unlink()
        self.assertEqual(run(self.home, self.pins)["verified_proofs"], 26)

    def test_tampered_content(self):
        (self.home / "word-dna" / (self.pins["dna.he"]+".json")).write_text("{}")
        with self.assertRaises(ValueError):
            run(self.home, self.pins)
        self.assertFalse((self.home / "genomes-v3").exists())

    def test_parent_links(self):
        for k, field in (("genome.v2", "learning_merkle"), ("bridge1.he", "dna_sha256"),
                         ("numeric.paths", "parent"), ("context", "audit"),
                         ("graph", "plan"), ("dna.grc", "layer_sha256")):
            data = copy.deepcopy(self.data)
            data[k][field] = "wrong"
            with self.assertRaises(ValueError):
                v3.validate(dict(self.pins, **{k: commitment(data[k])}), data)

    def test_missing_and_duplicate(self):
        for pins in ({}, dict(self.pins, graph=self.pins["plan"]), dict(self.pins, graph="../x")):
            with self.assertRaises(ValueError):
                v3.manifest(pins)

    def test_proof_binding(self):
        g = v3.manifest(self.pins)
        p = v3.bundle(g)["proofs"]["graph"]
        self.assertFalse(v3.verify(p, g, "audit"))
        for changes in (dict(root="0"*64), dict(count=27), dict(index=0), dict(siblings=[])):
            self.assertFalse(v3.verify(dict(p, **changes), g, "graph"))
        p["siblings"][0][1] = "0"*64
        self.assertFalse(v3.verify(p, g, "graph"))

    def test_broken_graph(self):
        self.data["graph"]["edges"].append(["a", "missing", "b"])
        self.pins["graph"] = commitment(self.data["graph"])
        with self.assertRaisesRegex(ValueError, "evidence graph"):
            v3.validate(self.pins, self.data)
