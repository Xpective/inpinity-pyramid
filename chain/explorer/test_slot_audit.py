import json
from pathlib import Path
import subprocess
import tempfile
import time
import unittest
from types import SimpleNamespace
from server import ROOT, DRAFT_ROOT
from slot_audit import Audit, NETWORK


class SlotAuditTest(unittest.TestCase):
    def test_routes(self):
        def read(port, path):
            self.assertEqual(port, 26657)
            if path == "/net_info":
                return {"result": {"n_peers": "4", "peers": ["private"]}}
            self.assertEqual(path, "/block?height=43")
            header = dict(height="43", chain_id=NETWORK, app_hash="A"*64)
            return {"result": {"block": {"header": header}}}

        server = SimpleNamespace(reader=read)
        audit = Audit()
        self.assertEqual(audit.read("peers", server, DRAFT_ROOT), (200, {"peers": 4}))
        self.assertEqual(audit.read("checkpoint/42", server, DRAFT_ROOT),
                         (200, dict(network=NETWORK, height="42", app_hash="a"*64)))
        for path in ["proof/0/1", "proof/1000000/2", "proof/1/9", "checkpoint/-1", "peers/"]:
            self.assertEqual(audit.read(path, server, DRAFT_ROOT)[0], 400)

    def test_limits(self):
        audit = Audit()
        with audit.lock:
            self.assertEqual(audit.page(None, None, 1, 1)[0], 429)
        audit.requests.extend([time.monotonic()]*30)
        self.assertEqual(audit.page(None, None, 1, 1)[0], 429)

    def test_genesis_in_browser_module(self):
        audit = Audit()
        base = ROOT / "artifacts/genesis"
        def page(start, count=1):
            status, data = audit.page(base, DRAFT_ROOT, start, count)
            self.assertEqual(status, 200)
            self.assertLess(len(json.dumps(data)), 32768)
            return data
        self.assertEqual(page(1,8)["next_slot"], 9)
        pages = [page(n) for n in (1, 250000, 1000000)]
        self.assertIsNone(pages[-1]["next_slot"])
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"pages.json"
            path.write_text(json.dumps(pages))
            subprocess.run(["node", "chain/explorer/test_slot_audit.js", str(path)], cwd=ROOT, check=True)
