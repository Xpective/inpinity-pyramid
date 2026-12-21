import unittest
from knowledge import chain_events as e

class EventObservationTest(unittest.TestCase):
    def test_read_only(self):
        d={"schema":"inpinity.event-index.v1","profile":{"network":"inpinity-pyramid-1","genesis_root":e.ROOT,"source":"rpc-observation"},
           "scope":"stored_window_not_live_tip","consensus_mutated":False,"reward_reserved":False,
           "independent_chain_trust":False,"head":"a"*64,"last_height":"2",
           "recent":[{"height":"2","transactions":17,"failed":1,"sub_batches":2}]}
        r=e.observe(d)
        self.assertEqual(r["transactions"],17)
        self.assertFalse(r["learning_mutated"])
        d["reward_reserved"]=True
        with self.assertRaises(ValueError):e.observe(d)
