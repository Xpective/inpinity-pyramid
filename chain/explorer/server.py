"""Loopback-only read-only INPINITY Explorer bridge (stdlib, no node writes)."""
from __future__ import annotations

import argparse
import gzip
import hashlib
import http.client
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[2]
MAX_JSON = 2 * 1024 * 1024
DRAFT_ROOT = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
STATIC = {
    "/explorer/": ("explorer/index.html", "text/html; charset=utf-8"),
    "/explorer/index.html": ("explorer/index.html", "text/html; charset=utf-8"),
    "/explorer/styles.css": ("explorer/styles.css", "text/css; charset=utf-8"),
    "/explorer/live.css": ("explorer/live.css", "text/css; charset=utf-8"),
    "/explorer/app.js": ("explorer/app.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/live.js": ("explorer/modules/live.js", "text/javascript; charset=utf-8"),
    "/explorer/assets/logo.png": ("explorer/assets/logo.png", "image/png"),
    "/favicon.ico": ("explorer/assets/logo.png", "image/png"),
    "/artifacts/genesis/manifest.json": ("artifacts/genesis/manifest.json", "application/json"),
    "/artifacts/genesis/pi_dec.bin.gz": ("artifacts/genesis/pi_dec.bin.gz", "application/gzip"),
    "/artifacts/genesis/phi_dec.bin.gz": ("artifacts/genesis/phi_dec.bin.gz", "application/gzip"),
}
ROUTES = {
    "/api/v1/status": (26657, "/status"),
    "/api/v1/validators": (26657, "/validators"),
    "/api/v1/genesis": (1317, "/inpinity/pyramid/v1/genesis_info"),
    "/api/v1/digits/pi": (1317, "/inpinity/pyramid/v1/digits/pi/0/10"),
    "/api/v1/digits/phi": (1317, "/inpinity/pyramid/v1/digits/phi/0/10"),
}


def reference(root: Path) -> dict:
    """Verify full archive hashes, then hash the prefix actually stored on chain."""
    base = root / "artifacts/genesis"
    m = json.loads((base / "manifest.json").read_text(encoding="utf-8"))
    n, rows, slots = (m[k] for k in ("N", "genesis_complete_rows", "genesis_slot_count"))
    if (m["schema_version"] != 1 or (n, rows, slots) != (1000000, 1000, 1000000)
            or slots != rows * rows or slots - 1 > n):
        raise ValueError("unexpected production reference geometry")
    result = {"complete_rows": str(rows), "slot_count": str(slots),
              "stored_digits_length": str(slots - 1), "artifact_digits_length": str(n),
              "draft_genesis_slot_root": DRAFT_ROOT, "merkle_status": "DRAFT_NOT_FROZEN"}
    for seq in ("pi", "phi"):
        with gzip.open(base / f"{seq}_dec.bin.gz", "rb") as f:
            raw = f.read(n + 1)
        if len(raw) != n or not raw.isdigit():
            raise ValueError("invalid digit artifact")
        if hashlib.sha256(raw).hexdigest() != m[f"{seq}_dec_sha256"]:
            raise ValueError("artifact hash mismatch")
        if raw[:10].decode("ascii") != m[f"{seq}_dec_first_10"]:
            raise ValueError("artifact reference digits mismatch")
        result[f"{seq}_stored_sha256"] = hashlib.sha256(raw[:slots - 1]).hexdigest()
        result[f"{seq}_first_10"] = raw[:10].decode("ascii")
    return result


def upstream(port: int, path: str) -> dict:
    # No URL forwarding, redirects, proxy env vars, request bodies or user headers.
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=3)
    try:
        conn.request("GET", path, headers={"Accept": "application/json"})
        response = conn.getresponse()
        if response.status != 200:
            raise ValueError("upstream HTTP error")
        data = response.read(MAX_JSON + 1)
        if len(data) > MAX_JSON:
            raise ValueError("upstream response too large")
        payload = json.loads(data)
        if not isinstance(payload, dict) or payload.get("error") is not None:
            raise ValueError("invalid upstream response")
        return payload
    finally:
        conn.close()


class Handler(BaseHTTPRequestHandler):
    def respond(self, status: int, data: bytes, kind: str) -> None:
        self.send_response(status)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Length", str(len(data)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Referrer-Policy", "no-referrer")
        self.send_header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
        self.end_headers()
        self.wfile.write(data)

    def reply_json(self, status: int, data: dict) -> None:
        self.respond(status, json.dumps(data, ensure_ascii=True).encode(), "application/json")

    def do_GET(self) -> None:
        port = self.server.server_address[1]
        if self.headers.get_all("Host") not in ([f"127.0.0.1:{port}"], [f"localhost:{port}"]):
            self.reply_json(403, {"error": "loopback Host required"})
            return
        path = self.path
        try:
            parsed = urlsplit(path)
        except ValueError:
            self.reply_json(400, {"error": "invalid request target"})
            return
        if parsed.scheme or parsed.netloc or parsed.query or parsed.fragment or path != parsed.path:
            self.reply_json(400, {"error": "unsupported request target"})
            return
        if path in ("/", "/explorer"):
            self.send_response(302)
            self.send_header("Location", "/explorer/")
            self.send_header("Content-Length", "0")
            self.end_headers()
            return
        if path == "/api/v1/reference":
            try:
                self.reply_json(200, reference(self.server.root))
            except (OSError, EOFError, ValueError, KeyError, TypeError):
                self.reply_json(503, {"error": "local production reference unavailable or invalid"})
            return
        if path in ROUTES:
            try:
                data = self.server.reader(*ROUTES[path])
            except (OSError, ValueError, http.client.HTTPException):
                self.reply_json(502, {"error": "local node endpoint unavailable or invalid"})
                return
            self.reply_json(200, data)
            return
        if path in STATIC:
            relative, kind = STATIC[path]
            source = (self.server.root / relative).resolve()
            if not source.is_relative_to(self.server.root):
                self.reply_json(403, {"error": "static path rejected"})
                return
            try:
                data = source.read_bytes()
            except OSError:
                self.reply_json(404, {"error": "static file unavailable"})
                return
            self.respond(200, data, kind)
            return
        self.reply_json(404, {"error": "route not allowed"})

    def do_POST(self) -> None:
        self.reply_json(405, {"error": "read-only bridge"})

    do_PUT = do_PATCH = do_DELETE = do_OPTIONS = do_POST


class Server(ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self, port: int = 8000, root: Path = ROOT, reader=upstream):
        self.root = root.resolve()
        self.reader = reader
        super().__init__(("127.0.0.1", port), Handler)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=8000)
    args = parser.parse_args()
    with Server(args.port) as server:
        print(f"INPINITY Explorer: http://127.0.0.1:{server.server_port}/explorer/", flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            print("Explorer stopped.")


if __name__ == "__main__":
    main()
