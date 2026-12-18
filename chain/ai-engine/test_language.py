import unittest
from pyramid_language import *

class LanguageTests(unittest.TestCase):
    def test_rows(self):
        pi, phi = load_genesis()
        self.assertEqual(row_pair(pi,phi,1),("3","1"))
        self.assertEqual(row_pair(pi,phi,2),("141","618"))
        self.assertEqual(row_pair(pi,phi,3),("59265","03398"))
        self.assertEqual(len(row_pair(pi,phi,1000)[0]),1999)

    def test_partitions(self):
        self.assertEqual(set(partitions("414")), {("4","1","4"),("4","14"),("41","4"),("414",)})
        self.assertEqual(len(list(partitions("12345"))),13)
        self.assertEqual(len(list(partitions("0"*1999,3))),3)
        self.assertEqual(list(partitions("01",2)),[("0","1"),("01",)])

    def test_hybrids(self):
        self.assertEqual(set(hybrids("141","618")), {"141","148","111","118","641","648","611","618"})
        self.assertEqual(list(hybrids("11","11")),["11"])

    def test_numerals(self):
        self.assertEqual(numeral("414","he"),"תיד")
        self.assertEqual(numeral("414","gr"),"ΥΙΔ")
        self.assertEqual(numeral("15","he"),"טו")
        self.assertEqual(numeral("0","gr"),"∅")
        self.assertEqual(gematria("שלום","he"),376)
        self.assertEqual(gematria("λόγος","gr"),373)

    def test_lexicon(self):
        self.assertEqual(list(lexical_matches("131",["אג"],"he")), [{"start":0,"end":2,"word":"אג"}])
        self.assertEqual(commitment({"a":1,"b":2}),commitment({"b":2,"a":1}))
        self.assertEqual(shuffled_control("12345",7),shuffled_control("12345",7))

if __name__ == "__main__":
    unittest.main()
