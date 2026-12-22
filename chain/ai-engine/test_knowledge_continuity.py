from copy import deepcopy
from pathlib import Path
import tempfile
import unittest

from knowledge import continuity as c
from knowledge import celestial_lab


class ContinuityTests(unittest.TestCase):
    def setUp(self):
        raw = celestial_lab.CATALOG.read_bytes()
        self.params = dict(chain_id="inpinity-study", genesis_root="a"*64,
                           raw=raw, catalogue_pin=celestial_lab.catalogue_pin(raw),
                           focus=c.FOCUS, slots=1000000, pattern=c.PATTERN)

    def add(self, history, end, **changes):
        previous = history[-1]["passport"]["passport_sha256"] if history else ""
        return c.append(history, previous, window_end=str(end), **dict(self.params, **changes))

    def test_schedule_and_recovery(self):
        a = self.add([], 100)
        b = self.add(a, 200)
        d = self.add(b, 400, slots=5256000000)
        e = self.add(d, 500)
        p = [x["passport"] for x in e]
        self.assertEqual([x["change"] for x in p], ["initial","unchanged","changed","changed"])
        self.assertEqual([x["missing_windows_before"] for x in p], ["0","0","1","0"])
        self.assertEqual(p[2]["window_start"], "301")
        self.assertEqual(p[1]["content_sha256"], p[0]["content_sha256"])
        self.assertEqual(p[3]["content_sha256"], p[0]["content_sha256"])
        self.assertNotEqual(p[3]["passport_sha256"], p[0]["passport_sha256"])
        self.assertEqual(c.verify_history(e,p[-1]["passport_sha256"]),p[-1])
        for x in p:
            self.assertFalse(x["active_knowledge"])
            self.assertFalse(x["stored_on_chain"])
            self.assertFalse(x["chain_anchor_verified"])
        self.assertEqual(c.restore_content(e[0]["content"],p[0]["content_sha256"]),e[0]["content"])
        self.assertEqual(self.add([],300)[0]["passport"]["missing_windows_before"],"2")

    def test_tampering(self):
        a = self.add([], 100)
        b = self.add(a, 200)
        pin = b[-1]["passport"]["passport_sha256"]
        for bad in (b[1:], b[:1], list(reversed(b))):
            with self.assertRaises(ValueError):
                c.verify_history(bad,pin)
        for key in ("catalogue_base64","runtime_files_sha256","celestial_report","flower_report"):
            bad = deepcopy(b)
            bad[0]["content"][key] = "changed"
            with self.assertRaises(ValueError):
                c.verify_history(bad,pin)
        bad = deepcopy(a)
        body = bad[0]["content"]
        body["flower_report"]["orbit_size"] = 99
        # A rehashed counterfeit must still fail semantic replay.
        forged = c.pin(c.CONTENT,body)
        with self.assertRaises(ValueError):
            c.restore_content(body,forged)
        for end in (0,99,100,150,1<<64):
            with self.assertRaises(ValueError):
                self.add(a,end)
        with self.assertRaises(ValueError):
            self.add(a,200,chain_id="different")
        with self.assertRaises(ValueError):
            self.add(a,200,genesis_root="b"*64)
        with self.assertRaises(ValueError):
            c.verify_history(b,"0"*64)

    def test_file_roundtrip(self):
        a = self.add([],100)
        with tempfile.TemporaryDirectory() as d:
            path = Path(d)/"history.json"
            c.write_new(path,a)
            self.assertEqual(c.read_history(path),a)
            with self.assertRaises(FileExistsError):
                c.write_new(path,a)
            path.write_bytes(path.read_bytes()+b"\n")
            with self.assertRaises(ValueError):
                c.read_history(path)


if __name__ == "__main__":
    unittest.main()
