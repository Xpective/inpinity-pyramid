import unittest

from knowledge_cycle_timing import Timing,STAGES


class TimingTests(unittest.TestCase):
    def test_exact_ceiling_and_height_budget(self):
        ticks=iter([x for i in range(6) for x in (i*2000000,i*2000000+1000001)])
        t=Timing(lambda:next(ticks))
        for name in STAGES:
            with t.measure(name):pass
        result=t.report(100,110,120,125)
        self.assertEqual(result["stage_ms"],dict.fromkeys(STAGES,2))
        self.assertEqual(result["measured_pre_sign_stage_ms"],10)
        self.assertEqual(result["remaining_blocks_at_pre_sign_tip"],80)
        self.assertEqual(result["blocks_between_observation_and_inclusion"],15)
        self.assertFalse(result["production_authorized"])
        for args in ((100,110,109,125),(100,110,120,201),(101,110,120,125)):
            with self.assertRaises(ValueError):t.report(*args)

    def test_failed_stage_not_counted(self):
        t=Timing(lambda:0)
        with self.assertRaises(RuntimeError):
            with t.measure("orchestrate"):raise RuntimeError("fixture")
        self.assertEqual(t.values,{})
        with t.measure("orchestrate"):
            with self.assertRaises(ValueError):
                with t.measure("replicate"):pass
        with self.assertRaises(ValueError):
            with t.measure("orchestrate"):pass
        with self.assertRaises(ValueError):t.report(100,110,120,125)


if __name__=="__main__":unittest.main()
