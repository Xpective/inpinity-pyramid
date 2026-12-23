import unittest

import testnet_readiness as readiness


class TestnetCIGatesTest(unittest.TestCase):
    def test_missing_failed_pending_and_green_detached_reports(self):
        revision="a"*40
        def row(name,status,conclusion):
            return {"name":name,"head_sha":revision,"id":1 if name=="go-ci" else 2,
                    "status":status,"conclusion":conclusion}
        pending=row("go-ci","queued",None)
        failed=row("repository-checks","completed","failure")
        observations=readiness.ci_observations([pending,failed],revision)
        self.assertEqual(readiness.ci_blockers(observations),["repository-checks:failure","go-ci:queued"])
        self.assertTrue(all(not r["source_authenticated"] for r in observations))
        self.assertEqual(readiness.ci_blockers(readiness.ci_observations([],revision)),["repository-checks:missing","go-ci:missing"])
        both=[row(name,"completed","success") for name in ("go-ci","repository-checks")]
        observations=readiness.ci_observations(both,revision)
        self.assertEqual(readiness.ci_blockers(observations),[])
        self.assertTrue(all(not r["source_authenticated"] for r in observations))
        with self.assertRaises(ValueError):
            readiness.ci_observations(both,"b"*40)
        with self.assertRaises(ValueError):
            readiness.ci_observations([pending,pending],revision)
