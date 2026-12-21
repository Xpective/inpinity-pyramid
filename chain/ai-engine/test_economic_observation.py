import unittest
from unittest.mock import patch
from knowledge import economic_observation as e

class EconomicObservationTest(unittest.TestCase):
    def test_separation(self):
        economy={"schema":"inpinity.advanced-economy.study.v1","status":"SYNTHETIC_OFFLINE_ONLY","live_execution":False,"shares":{},"creator_window_end":"100"}
        creator={"status":"SYNTHETIC_OFFLINE_ONLY","authenticated":False,"automatic_sanction":False,"project":"fixture","checks":{}}
        with patch.object(e.chain_events,"observe",return_value={"kind":"observation"}),patch.object(e,"read",side_effect=[{},economy,creator,{}]):
            r=e.run()
            self.assertIsNone(r["live_market_volume"])
            self.assertFalse(r["reward_reserved"])
        economy["live_execution"]=True
        with patch.object(e.chain_events,"observe",return_value={}),patch.object(e,"read",side_effect=[{},economy,creator,{}]):
            with self.assertRaises(ValueError):e.run()
