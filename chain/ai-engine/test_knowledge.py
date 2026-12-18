import unittest
from knowledge_search import encode_word, paths, search
from knowledge_memory import Memory

class KnowledgeTests(unittest.TestCase):
    def test_encoding(self):
        self.assertEqual(encode_word("λόγος","gr")["digits"], "3070370200")
        self.assertEqual(encode_word("שלום","he")["sum"], 376)

    def test_paths(self):
        for mode in ("row","stream","vertical","left","right"):
            self.assertEqual(sorted(s for p in paths(5,mode) for s in p), list(range(25)))

    def test_hybrid(self):
        hits = list(search("3141","1618","148",2,source="hybrid"))
        self.assertEqual(hits[0]["slots"], [2,3,4])
        self.assertEqual(hits[0]["sources"], ["pi","pi","phi"])
        self.assertEqual(list(search("3141","1618","148",2,source="pi")), [])
        reverse_hits = list(search("3141","1618","841",2,reverse=True))
        self.assertEqual(len(reverse_hits), 1)
        self.assertEqual(reverse_hits[0]["slots"], [4,3,2])
        self.assertEqual(reverse_hits[0]["sources"], ["phi","pi","pi"])
        self.assertEqual(list(search("3141","1618","814",2,reverse=True)), [])

    def test_memory(self):
        m = Memory(":memory:")
        try:
            claim = {"word":"logos"}
            a = m.append(claim,"experiment")
            self.assertEqual(a,m.append(claim,"experiment"))
            self.assertEqual(m.checkpoint()["count"],1)
            m.append(claim,"review","rejected",a)
            self.assertEqual(m.checkpoint()["count"],2)
            with self.assertRaises(ValueError):
                m.append({"other":1},"review","supported",a)
            with self.assertRaises(ValueError):
                m.append(claim,"review","supported")
        finally:
            m.close()

if __name__ == "__main__":
    unittest.main()
