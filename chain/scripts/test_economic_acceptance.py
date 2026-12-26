import json
import unittest
from economic_acceptance import verify


class EconomicAcceptanceTests(unittest.TestCase):
    def test_requires_execution(self):
        required = {("p", "TestA"), ("p", "TestB")}
        events = [{"Package": "p", "Test": test, "Action": action}
                  for test in ("TestA", "TestB") for action in ("run", "pass")]
        events.append({"Package": "p", "Action": "pass"})

        def run(rows):
            return verify(map(json.dumps, rows), required)

        self.assertEqual(run(events), sorted(required))
        for bad in (events[1:], events[:-1], events[:-2], events + [events[1]],
                    events + [{"Package": "p", "Test": "TestA", "Action": "skip"}],
                    events + [{"Package": "q", "Action": "fail"}],
                    events + [{"Package": "p", "Action": "output", "Output": "ok p (cached)"}]):
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                run(bad)


if __name__ == "__main__":
    unittest.main()
