import unittest
import testnet_readiness as readiness

class TestnetCIGatesTest(unittest.TestCase):
    def test_missing_failed_pending_and_green_detached_reports(self):
        revision="a"*40
        names=("repository-checks","go-ci","sc-reference")
        def row(name,status,conclusion):
            return {"name":name,"head_sha":revision,"id":names.index(name)+1,
                    "status":status,"conclusion":conclusion}
        pending=row("go-ci","queued",None)
        failed=row("repository-checks","completed","failure")
        observations=readiness.ci_observations([pending,failed],revision)
        self.assertEqual(readiness.ci_blockers(observations),["repository-checks:failure","go-ci:queued","sc-reference:missing"])
        self.assertTrue(all(not r["source_authenticated"] for r in observations))
        self.assertEqual(readiness.ci_blockers(readiness.ci_observations([],revision)),[name+":missing" for name in names])
        both=[row(name,"completed","success") for name in names[:2]]
        self.assertEqual(readiness.ci_blockers(readiness.ci_observations(both,revision)),["sc-reference:missing"])
        for status,conclusion in (("queued",None),("in_progress",None),("completed","failure"),("completed","skipped"),("completed","cancelled")):
            with self.subTest(status=status,conclusion=conclusion):
                observations=readiness.ci_observations(both+[row("sc-reference",status,conclusion)],revision)
                self.assertEqual(readiness.ci_blockers(observations),["sc-reference:"+(conclusion or status)])
        all_green=both+[row("sc-reference","completed","success")]
        observations=readiness.ci_observations(all_green,revision)
        self.assertEqual(readiness.ci_blockers(observations),[])
        self.assertTrue(all(not r["source_authenticated"] for r in observations))
        for bad in ([pending,pending], [None], [dict(all_green[0],name="unknown")],
                    [all_green[0],dict(all_green[1],id=all_green[0]["id"])],
                    both+[dict(all_green[2],head_sha="b"*40)],
                    both+[dict(all_green[2],status="in_progress")]):
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                readiness.ci_observations(bad,revision)
        with self.assertRaises(ValueError):
            readiness.ci_observations(all_green,"b"*40)
