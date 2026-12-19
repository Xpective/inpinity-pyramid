"""Synthetic acceptance-check fixtures; never read the user's AI ledger."""
import base64
import unittest
from unittest.mock import Mock, patch
from local_check import Client, CheckError, ROOT, check_ai, check_chain, run


def b64(value):
    return base64.b64encode(bytes.fromhex(value)).decode()


def fixture():
    ref = {"complete_rows": "1000", "slot_count": "1000000",
           "stored_digits_length": "999999", "draft_genesis_slot_root": ROOT,
           "pi_stored_sha256": "11" * 32, "phi_stored_sha256": "22" * 32,
           "pi_first_10": "1415926535", "phi_first_10": "6180339887"}
    audit = {"version": 34, "head": "lesson", "contexts": 29,
             "network": {"version": 3, "head": "link"}}
    return {
        "status": {"result": {"node_info": {"network": "inpinity-pyramid-1"},
                              "sync_info": {"catching_up": False, "latest_block_height": "2154"}}},
        "genesis": {"complete_rows": "1000", "slot_count": "1000000",
                    "genesis_slot_root": b64(ROOT), "pi_digits_length": "999999",
                    "phi_digits_length": "999999", "pi_digits_sha256": b64("11" * 32),
                    "phi_digits_sha256": b64("22" * 32)},
        "reference": ref,
        "digits/pi": {"sequence": "pi", "start_index": "0", "digits": ref["pi_first_10"]},
        "digits/phi": {"sequence": "phi", "start_index": "0", "digits": ref["phi_first_10"]},
        "validators": {"result": {"total": "1"}},
        "ai/memory": {"kind": "inpinity-memory-pyramid", "lesson_version": 34,
                      "lesson_head": "lesson", "link_version": 3, "link_head": "link"},
        "ai/audit": audit,
        "ai/ask": {"answer": None, "reason": "unknown", "head": "lesson",
                   "dictionary": {"candidates": [{"glosses": ["mouse (animal)"]}]}},
    }


class ClientRetryTests(unittest.TestCase):
    def simulate(self, statuses, route="ai/memory", wait=5):
        clock=[0.0]
        conn=Mock()
        responses=[]
        for status in statuses:
            response=Mock(status=status)
            response.read.return_value=b'{"ok":true}'
            responses.append(response)
        conn.getresponse.side_effect=responses
        def sleep(seconds):
            clock[0]+=seconds
        with patch("local_check.http.client.HTTPConnection",return_value=conn), \
             patch("local_check.time.monotonic",side_effect=lambda:clock[0]), \
             patch("local_check.time.sleep",side_effect=sleep):
            try:
                result=Client(wait=wait).get(route)
            except CheckError as exc:
                result=exc
        self.assertEqual(conn.close.call_count,conn.request.call_count)
        return result,conn.request.call_count,clock[0]

    def test_ai_busy_then_ready(self):
        result,count,elapsed=self.simulate([429,200])
        self.assertEqual(result,{"ok":True})
        self.assertEqual((count,elapsed),(2,2.0))

    def test_busy_deadline(self):
        result,count,elapsed=self.simulate([429,429,429])
        self.assertIsInstance(result,CheckError)
        self.assertIn("HTTP 429; AI busy",str(result))
        self.assertEqual((count,elapsed),(3,5.0))

    def test_no_retry_unexpected_status_or_route(self):
        for status,route in ((400,"ai/memory"),(429,"status"),(429,"ai/research-word-answer-submit")):
            result,count,elapsed=self.simulate([status],route)
            self.assertIsInstance(result,CheckError)
            self.assertEqual((count,elapsed),(1,0.0))

    def test_readiness_retry_unchanged(self):
        result,count,elapsed=self.simulate([502,503,200],route="status")
        self.assertEqual(result,{"ok":True})
        self.assertEqual((count,elapsed),(3,4.0))


class LocalCheckTests(unittest.TestCase):
    def setUp(self):
        self.data = fixture()

    def get(self, path, body=None):
        return self.data[path]

    def test_pass(self):
        self.assertIn("height=2154", check_chain(self.get))
        self.assertIn("memory unchanged", check_ai(self.get))

    def test_bad_prefix(self):
        self.data["genesis"]["pi_digits_sha256"] = b64("33" * 32)
        with self.assertRaisesRegex(CheckError, "prefix hash"):
            check_chain(self.get)

    def test_chain_failure_does_not_skip_ai(self):
        del self.data["status"]
        lines = []
        self.assertEqual(run(self.get, emit=lines.append), 1)
        self.assertTrue(any(x.startswith("PASS ai:") for x in lines))

    def test_changed_memory(self):
        count = 0
        def reader(path, body=None):
            nonlocal count
            result = self.get(path, body)
            if path == "ai/audit":
                count += 1
                if count == 2:
                    return dict(result, version=35)
            return result
        with self.assertRaisesRegex(CheckError, "memory changed"):
            check_ai(reader)


if __name__ == "__main__":
    unittest.main()
