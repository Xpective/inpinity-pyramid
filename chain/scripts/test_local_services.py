"""Integration checks with a temporary HOME, a fake RPC and the real Explorer."""
import base64
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
import tempfile
import unittest

import local_services as svc


class LocalServicesTest(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name) / "Test Home"
        self.run_dir = self.root / ".inpinity-local"
        self.run_dir.mkdir(parents=True, mode=0o700)
        self.home = self.root / "inpinity-genesis-validation-1"
        self.env = dict(os.environ, HOME=str(self.root))
        self.env["PATH"] = str(Path(sys.executable).parent) + os.pathsep + os.environ["PATH"]

    def invoke(self, action, success=True):
        result = subprocess.run([str(Path(__file__).with_name(action + ".sh"))],
                                env=self.env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                text=True, timeout=20)
        self.assertEqual(result.returncode == 0, success, result.stdout)
        return result.stdout

    def fixture(self):
        for path in ["config/app.toml", "config/config.toml", "config/priv_validator_key.json",
                     "config/node_key.json", "data/blockstore.db/test", "data/state.db/test",
                     "data/application.db/test"]:
            item = self.home / path
            item.parent.mkdir(parents=True, exist_ok=True)
            item.write_text("# fake")
        (self.home / "data/priv_validator_state.json").write_text('{"height":"9250"}')
        pyramid = dict(genesis_slot_root=base64.b64encode(bytes.fromhex(svc.ROOT)).decode(),
                       genesis_complete_rows="1000", genesis_slot_count="1000000")
        genesis = dict(chain_id=svc.NETWORK, app_state=dict(pyramid=pyramid))
        (self.home / "config/genesis.json").write_text(json.dumps(genesis))
        fake = self.run_dir / "bin/chaind"
        fake.parent.mkdir()
        fake.write_text("""#!/usr/bin/env python3
from http.server import BaseHTTPRequestHandler, HTTPServer
class Status(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b'{"result":{"node_info":{"network":"inpinity-pyramid-1"},"sync_info":{"latest_block_height":"9251","catching_up":false}}}')
try:
    HTTPServer(("127.0.0.1", 26657), Status).serve_forever()
except KeyboardInterrupt:
    pass
""")
        fake.chmod(0o700)

    def test_missing_and_wrong_home(self):
        self.assertIn("Fehlt", self.invoke("start_testchain", False))
        self.assertFalse(self.home.exists())
        self.fixture()
        genesis = self.home / "config/genesis.json"
        original = genesis.read_text()
        genesis.write_text(original.replace(svc.NETWORK, "wrong"))
        self.assertIn("Chain-ID", self.invoke("start_testchain", False))
        genesis.write_text(original.replace("1000000", "4"))
        self.assertIn("Millionenprofil", self.invoke("start_testchain", False))
        genesis.write_text(original)
        (self.home / "data/priv_validator_state.json").write_text('{"height":"0"}')
        self.assertIn("Validatorzustand", self.invoke("start_testchain", False))

    def test_busy_port(self):
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 8001))
            sock.listen()
            self.assertIn("bereits belegt", self.invoke("start_explorer", False))
            self.assertIn("Kein Signal", self.invoke("stop_explorer", False))
            self.assertEqual(sock.getsockname()[1], 8001)

    def test_unknown_process(self):
        with subprocess.Popen(["sleep", "30"]) as other:
            try:
                (self.run_dir / "testchain.json").write_text(json.dumps(
                    {"pid": other.pid, "identity": "stale"}))
                self.assertIn("veraltet", self.invoke("stop_testchain"))
                self.assertIsNone(other.poll())
            finally:
                other.terminate()

    def test_lifecycle(self):
        self.fixture()
        self.addCleanup(self.invoke, "stop_testchain")
        self.addCleanup(self.invoke, "stop_explorer")
        self.assertIn("8001", self.invoke("start_explorer"))
        self.assertIn("9251", self.invoke("start_testchain"))
        for service in ("explorer", "testchain"):
            state = self.run_dir / (service + ".json")
            original = state.read_bytes()
            self.invoke("start_" + service)
            self.assertEqual(state.read_bytes(), original)
        status = self.invoke("status_testchain")
        self.assertIn("9251", status)
        self.assertIn("8001", status)
        self.assertIn("beendet", self.invoke("stop_testchain"))
        self.assertIn("bereits gestoppt", self.invoke("stop_testchain"))
        self.assertIn("8001", self.invoke("status_testchain"))
        self.assertIn("beendet", self.invoke("stop_explorer"))
        self.assertEqual(self.invoke("status_testchain").count("gestoppt"), 2)


if __name__ == "__main__":
    unittest.main()
