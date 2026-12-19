import copy
import unittest

from knowledge import pyramid_word_questions as q
from pyramid_language import commitment


def profile(word,code,total,line):
    return dict(word=word,language="de",code=code,encoding=dict(sum=total),
                dna_sha256="a"*64,report_sha256="b"*64,index_snapshot="c"*64,
                sample=dict(slots=list(range(1,len(code)+1))),
                source_records=[dict(source="fixture",line=line,source_sha256="d"*64,
                    payload_sha256="e"*64,senses=[dict(glosses=["source gloss"])] )])


class WordQuestionTests(unittest.TestCase):
    def test_single_word(self):
        p=profile("Japan","10116114",42,65)
        before=copy.deepcopy(p)
        r=q.build([p],None,[])
        self.assertEqual(p,before)
        self.assertEqual([x["kind"] for x in r],["lexical_context","exact_path"])
        self.assertEqual(r[0]["evidence"][0]["line"],65)
        self.assertEqual(r[1]["words"][0]["slots"],p["sample"]["slots"])
        self.assertEqual(r,q.build([p],None,[]))
        for x in r:
            self.assertTrue(x["requires_human_review"])
            self.assertFalse(x["reward_reserved"])
            self.assertFalse(x["semantic_admitted"])
            self.assertEqual(x["id"],commitment(["pyramid-word-question-v1",
                {k:v for k,v in x.items() if k!="id"}]))

    def test_pair_separates_evidence(self):
        a,b=profile("Japan","10116114",42,65),profile("Japans","1011611419",61,1431)
        math=dict(geometry=dict(length=8,equal_digit_slots=8),code_relation="contained")
        link=dict(first="Japans",second="Japan",first_language="de",kind="form_of",
                  source="fixture",line=1431,source_sha256="d"*64)
        r=q.build([a,b],math,[link])
        self.assertEqual(len(r),3)
        self.assertEqual(r[0]["kind"],"relation_review")
        self.assertIn("8 gemeinsame",r[0]["observation"])
        self.assertIn("Grundform laut Quelle",r[0]["evidence"][2]["text"])
        self.assertNotEqual(r[0]["id"],q.build([a,b],math,[])[0]["id"])
        self.assertIn("Keine direkte",q.build([a,b],math,[])[0]["observation"])

    def test_missing_and_bounds(self):
        p=profile("Japan","10116114",42,65)
        p["source_records"][0]["senses"]=[]
        r=q.build([p],None,[])
        self.assertIn("fehlt eine Definition",r[0]["observation"])
        self.assertIsNone(r[0]["evidence"][0]["text"])
        for bad in ([],[p,p,p]):
            with self.assertRaises(ValueError):
                q.build(bad,None,[])
