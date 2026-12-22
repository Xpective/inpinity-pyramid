"""Provider-shaped synthetic fixtures; no network and no measured data."""
import json
import os
from pathlib import Path
import unittest
import horizons_archive as h


def response(body, days):
    text = (
        "Target body name: Test (" + body + ") {source: synthetic}\n"
        "Center body name: Earth (399)\n"
        "Center-site name: GEOCENTRIC\n"
        "RA format       : DEG\n"
        "Date_________JDTT, , , R.A.__(ICRF), DEC,\n"
        "$$SOE\n"
        + "".join(f"{2451545+d}.000000000, , , 359.99999999, -0.0000005,\n" for d in days)
        + "$$EOE\n"
    )
    return json.dumps({"signature": {"version": h.VERSION, "source": "NASA/JPL Horizons API"},
                       "result": text}).encode()


class HorizonsArchiveTest(unittest.TestCase):
    def fixture(self):
        days = [0, 1, 2]
        data = {body: response(body, days) for body in h.BODIES}
        manifest = h.make_archive(days, data, "synthetic-test")
        return data, manifest, h.pin(h.SCHEMA, h.canonical(manifest))

    def test_roundtrip(self):
        data, manifest, pin = self.fixture()
        table, meta, ep = h.normalize(manifest, pin, data)
        self.assertEqual(len(table.splitlines()), 22)
        self.assertIn(b"0,naif:10,0,-2\n", table)
        self.assertIn(b"172800,naif:699,0,-2\n", table)
        self.assertEqual(json.loads(meta)["evidence"], "synthetic-test")
        self.assertEqual(ep, h.pin(h.EPHEMERIS, meta))
        self.assertEqual(h.normalize(manifest, pin, data), (table, meta, ep))
        if os.environ.get("INPINITY_HORIZONS_VECTOR_DIR"):
            directory = Path(os.environ["INPINITY_HORIZONS_VECTOR_DIR"])
            (directory / "ephemeris.csv").write_bytes(table)
            (directory / "ephemeris.json").write_bytes(meta)
            (directory / "pin.txt").write_text(ep, encoding="ascii")

    def test_reject(self):
        data, manifest, pin = self.fixture()
        for old, new in [
            (b"JDTT", b"JDUT"), (b"ICRF", b"B1950"),
            (b"GEOCENTRIC", b"LOCAL"), (b"Test (10)", b"Test (499)"),
            (b"359.99999999", b"360.0"), (b"2451545.000000000", b"2451545.1"),
            (b"$$EOE", b"$$BAD"), (b"1.3", b"9.9"),
        ]:
            with self.subTest(old=old):
                damaged = dict(data)
                damaged["10"] = damaged["10"].replace(old, new, 1)
                with self.assertRaises(ValueError):
                    h.make_archive([0, 1, 2], damaged, "synthetic-test")
        damaged = dict(data)
        damaged["10"] += b" "
        with self.assertRaises(ValueError):
            h.normalize(manifest, pin, damaged)
        with self.assertRaises(ValueError):
            h.normalize(manifest, "0" * 64, data)
        with self.assertRaises(ValueError):
            h.make_archive([0, 1, 1], data, "synthetic-test")

    def test_request_profile(self):
        from urllib.parse import urlparse, parse_qs
        q = parse_qs(urlparse(h.request_url("301", [0, 2])).query)
        self.assertEqual(q["CENTER"], ["500@399"])
        self.assertEqual(q["TIME_TYPE"], ["TT"])
        self.assertEqual(q["TLIST"], ["'2451545.0' '2451547.0'"])
        self.assertEqual(q["QUANTITIES"], ["1"])


if __name__ == "__main__":
    unittest.main()
