import tempfile,unittest,sys
from pathlib import Path
from knowledge import mathematical_queue as q, mathematical_geometry as geo, mathematical_cycle as cycle, flower_symmetry as flower, celestial_lab as celestial

class ResearchPriorityGeometryTest(unittest.TestCase):
    def setUp(self):
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
        tmp=tempfile.TemporaryDirectory();self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name).resolve();self.home=self.root/"ai";self.home.mkdir()

    def test_queue_replays_and_deduplicates(self):
        from test_research_arithmetic import admit
        from block_evidence import digest
        prime=admit(self.home,self.root,"prime-list-v1",{"limit":2})
        fib=admit(self.home,self.root,"fibonacci-v1",{"n":7})
        # Same proposed task for distinct Fibonacci task identities:
        # F(7)=13 and F(6)=8 do not both require coverage, so use two
        # different unresolved questions and verify stable ranking.
        fib2=admit(self.home,self.root,"fibonacci-v1",{"n":11})
        inv=[]
        for i,row in enumerate((fib,fib2)):
            s=sorted([row,prime],key=lambda x:x["task_pin"])
            req={"kind":"fibonacci-prime-v1","fibonacci_task":row["task_pin"],"prime_task":prime["task_pin"]}
            cur=cycle.evaluate(self.home,s,digest(s),req,digest(req))
            path=self.root/("journal-%d"%i);path.mkdir()
            v=cycle.append(self.home,path,cycle.ZERO,s,digest(s),req,digest(req),cur["cycle_sha256"],"initial",True)
            inv.append({"journal":str(path),"head":v["revision_sha256"]})
        inv.sort(key=lambda x:x["head"]);pin=digest(inv)
        report=q.build(self.home,inv,pin);body=report["body"]
        self.assertEqual([x["estimated_limit"] for x in body["tasks"]],[3,9])
        self.assertEqual([x["priority"] for x in body["tasks"]],[1,2])
        self.assertEqual(q.build(self.home,inv,pin),report)
        self.assertFalse(body["automatic_task_execution"])
        with self.assertRaises(ValueError):q.build(self.home,inv,"0"*64)
        with self.assertRaises(ValueError):q.build(self.home,inv+inv,digest(inv+inv))
        self.assertEqual(sum(len(list(Path(v["journal"]).iterdir())) for v in inv),2)

    def test_geometry_reuses_existing_models(self):
        from test_research_arithmetic import admit
        from block_evidence import digest
        import canonical_work as w
        rows=sorted([admit(self.home,self.root,k,v) for k,v in (("sqrt2-prefix-v1",{"digits":20}),("fibonacci-v1",{"n":12}))],key=lambda x:x["task_pin"])
        selection=self.root/"selection.json";w.write_new(selection,rows);sp=digest(rows)
        def run(req):return geo.study(self.home,selection,sp,req,digest(req))["body"]
        p=run({"kind":"pyramid-row-v1","slot":1000001})
        self.assertEqual(p["source"]["coordinate"]["row"],1001)
        self.assertEqual(p["ratio"],["2001","1001"])
        self.assertTrue(all(x["comparison"]=="above" for x in p["comparisons"]))
        f=run({"kind":"flower-distance-v1","points":[[1,0],[0,0],[0,1]]})
        self.assertEqual(f["ratio"],["1","1"]);self.assertTrue(f["compare_squared_bounds"])
        self.assertEqual(f["source"]["orbit_size"]*f["source"]["stabilizer_size"],12)
        self.assertTrue(all(x["comparison"]=="below" for x in f["comparisons"]))
        import json
        raw=celestial.CATALOG.read_bytes();cat=json.loads(raw)
        focus=[x["id"] for x in cat["stars"] if x["active"]][:3]
        c=run({"kind":"celestial-triangle-v1","catalogue":str(celestial.CATALOG),"catalogue_pin":celestial.catalogue_pin(raw),"focus":focus,"slots":1000000})
        self.assertFalse(c["physical_inference"]);self.assertIn("float_angles_descriptive_only",c["source"]["limitations"])
        with self.assertRaises(ValueError):run({"kind":"flower-distance-v1","points":[[0,0]]})
        with self.assertRaises(ValueError):geo.study(self.home,selection,sp,{"kind":"pyramid-row-v1","slot":1},"0"*64)
