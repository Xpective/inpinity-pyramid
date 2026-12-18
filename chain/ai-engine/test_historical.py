import unittest
from linguistics.numeral_systems import encode
from linguistics.etymology import relationship
from knowledge.evolution_tree import descendants
from knowledge.semantic_atlas import locate

class HistoricalTests(unittest.TestCase):
    def test_ordinal(self):
        self.assertEqual(encode("abc","latin-ordinal")["sum"],6)
        self.assertEqual(encode("ё","russian-ordinal")["sum"],7)
        with self.assertRaises(ValueError):
            encode("ä","latin-ordinal")

    def test_tree(self):
        edges=[relationship("a","b","fixture","1"),relationship("b","a","fixture","2")]
        self.assertEqual(len(descendants(edges,"a")),1)

    def test_atlas(self):
        self.assertEqual(locate("a","latin-ordinal","3141","1618",rows=2)["status"],"numeric hypothesis")
