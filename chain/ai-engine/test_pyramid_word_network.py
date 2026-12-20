import unittest
from knowledge import pyramid_word_network as nw
from pyramid_language import commitment


def sample_node(code,slots,language="de",total=1):
    return dict(id=language+code,code=code,language=language,sums=[total],
                sample=dict(slots=slots))


class WordNetworkTests(unittest.TestCase):
    def test_seek_archived_word_by_exclusive_cursor(self):
        pages = [dict(after_code=x) for x in ("", "1000", "1200", "1300", "1500", "1600")]
        info = {"system": nw.ni.SYSTEMS["de"]}
        # Maus = 13 1 21 19. Exact last code of a page stays on that page.
        code = nw.ni.encode("Maus", info["system"])["digits"]
        self.assertEqual(nw.selected_pages(pages, info, "Maus"), pages[3:5])
        pages[4]["after_code"] = code
        self.assertEqual(nw.selected_pages(pages, info, "Maus"), pages[3:5])
        self.assertEqual(nw.selected_pages(pages, info, None), pages[:2])

    def test_numeric(self):
        for a,b,expected in (("1234","1234","identical"),("1234","4321","reversed"),
            ("1234","123456","contained"),("1234","654321","reverse_contained"),
            ("1234","5678",None)):
            self.assertEqual(nw.numeric(a,b),expected)
            self.assertEqual(nw.numeric(b,a),expected)

    def test_geometry_and_direction(self):
        a=sample_node("1234",[1,2,3,4])
        b=sample_node("4321",[4,3,2,1],"he")
        r=nw.relation(a,b)
        self.assertEqual(r["geometry"]["kind"],"identical")
        self.assertEqual(r["geometry"]["direction"],"opposite")
        self.assertEqual(r["geometry"]["equal_digit_slots"],4)
        self.assertTrue(r["cross_language"])
        self.assertFalse(r["semantic_evidence"])
        c=sample_node("2345",[2,3,4,5])
        self.assertEqual(nw.relation(a,c)["geometry"]["kind"],"partial")
        d=sample_node("123456",[1,2,3,4,5,6])
        self.assertEqual(nw.relation(a,d)["geometry"]["kind"],"contained")

    def test_distinct_geometry_and_code(self):
        a=sample_node("1234",[1,2,3,4])
        b=sample_node("1234",[5,6,7,8],"he")
        self.assertIsNone(nw.relation(a,b)["geometry"])
        self.assertEqual(nw.relation(a,b)["code_relation"],"identical")
        c=sample_node("9876",[1,2,3,4],total=2)
        r=nw.relation(a,c)
        self.assertEqual(r["geometry"]["equal_digit_slots"],0)
        self.assertIsNone(r["code_relation"])
        self.assertEqual(r["shared_sums"],[])
        self.assertIsNone(nw.relation(a,sample_node("9876",[8,9,10,11],total=2)))

    def test_archived_scope(self):
        pi=phi="312456789"
        def report(code,word,language):
            return dict(language=language,source=language,report_sha256="a"*64,index_snapshot="b"*64,
                        after_code="",rows=3,slots=9,prefix_sha256=commitment([pi,phi]),matched_codes=1,
                        results=[dict(code=code,words=[dict(word=word,entry_lines=[1],
                        encoding=dict(digits=code,sum=10),letters=[])],
                        sample=dict(target=code,slots=list(range(1,len(code)+1)),sources=["pi"]*len(code)))])
        a=report("3124","cabd","de")
        b=report("31245","cabde","en")
        r=nw.build([a,b],pi,phi,3,word="CABD")
        self.assertEqual(r["examined_nodes"],2)
        self.assertEqual(r["focus_nodes"],1)
        self.assertEqual(r["relation_count"],1)
        self.assertEqual(r["relations"][0]["geometry"]["length"],4)
        self.assertEqual(nw.build([a,b],pi,phi,3,word="missing")["relation_count"],0)
        with self.assertRaises(ValueError):
            nw.build([a,a],pi,phi,3)
        b["results"][0]["sample"]["sources"][0]="invalid"
        with self.assertRaises(ValueError):
            nw.build([a,b],pi,phi,3)

    def test_empty_and_bounds(self):
        self.assertEqual(nw.build([],"1","1",1)["examined_nodes"],0)
        for word in ("","x"*65):
            with self.assertRaises(ValueError):
                nw.build([],"1","1",1,word=word)
        with self.assertRaises(ValueError):
            nw.build([],"1","1",1001)
