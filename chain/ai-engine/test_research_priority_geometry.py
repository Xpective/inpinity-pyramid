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
        from knowledge import mathematical_executor as ex
        import canonical_work as w
        file=self.root/"inventory.json";w.write_new(file,inv)
        args=(self.home,file,pin,report["report_sha256"])
        with self.assertRaises(ValueError):ex.run(*args,1,3)
        with self.assertRaises(ValueError):ex.run(self.home,file,pin,"0"*64,1,3,True)
        with self.assertRaises(ValueError):ex.run(*args,5,3,True)
        out=ex.run(*args,2,3,True)["body"]
        self.assertEqual(out["prime_limit_sum"],3)
        self.assertEqual(out["remaining_tasks"],1)
        self.assertEqual(out["results"][0]["result"]["result"]["primes"],[2,3])
        self.assertFalse(out["reviewer_quorum_verified"])
        self.assertEqual(ex.run(*args,2,2,True)["body"]["results"],[])
        from knowledge import mathematical_execution_journal as ej
        root=self.root/"execution"
        plan=ej.init(*args,2,12,root,True);pp=plan["plan_sha256"];head=plan["progress_head"]
        self.assertEqual(plan["selected_tasks"],2)
        with self.assertRaises(ValueError):ej.run(self.home,file,root,pp,"resume",head,1)
        first=ej.run(self.home,file,root,pp,"resume",head,1,True)["body"]
        self.assertEqual(first["completed_tasks"],1);self.assertIsNone(first["final_report"])
        saved=ej.file(root,0).read_bytes()
        with self.assertRaises(ValueError):ej.run(self.home,file,root,pp,"resume",head,1,True)
        second=ej.run(self.home,file,root,pp,"resume",first["progress_head"],1,True)["body"]
        self.assertEqual(second["final_report"],ex.run(*args,2,12,True))
        self.assertEqual(ej.file(root,0).read_bytes(),saved)
        self.assertEqual(ej.run(self.home,file,root,pp,"inspect",second["progress_head"])["body"],second)
        self.assertEqual(ej.run(self.home,file,root,pp,"resume",second["progress_head"],1,True)["body"],second)
        with self.assertRaises(ValueError):ej.run(self.home,file,root,"0"*64,"inspect")
        part=ej.file(root,1);value=w.read(part,ej.MAX_RECORD);part.unlink()
        value["body"]["result"]["result"]["result"]["primes"]=[2,3,5,7,9]
        value["checkpoint_sha256"]=digest(value["body"]);w.write_new(part,value)
        with self.assertRaisesRegex(ValueError,"checkpoint replay mismatch"):ej.run(self.home,file,root,pp,"inspect")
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


    def test_control_census_exact_ties(self):
        from fractions import Fraction as F
        from knowledge import mathematical_patterns as pat
        r=pat.census(F(2),[F(1),F(2),F(3),F(4)],F(3,2),F(5,2))
        self.assertEqual(r["focus_distance"],["0","1"])
        self.assertEqual(r["rank_including_focus"],[1,2])
        self.assertEqual(r["control_fraction_at_least_as_close"],["1","4"])
        self.assertEqual(r["farther"],3)
        with self.assertRaises(ValueError):pat.census(F(2),[],F(1),F(3))
