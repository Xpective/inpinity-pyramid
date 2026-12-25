"""Loopback-only INPINITY Explorer bridge; optional local answer inbox, no node writes."""
from __future__ import annotations

import argparse
import gzip
import hashlib
import http.client
import json
import re
import subprocess
import sys
import ai_bridge
import local_check
import reward_sim
import answer_inbox
import answer_review
import followup_dialogue
import sqlite3
import slot_audit
import live_batches
import wallet_observation
import transaction_observation
import native_observation
import evm_candidate_observation
import native_validator_monitor
import module_check
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[2]
# Fixed repository code only, never a request-supplied import path.
sys.path.insert(0, str(ROOT / "chain/scripts"))
import economy_millennium
import economy_distribution
import event_index
import economy_advanced
import governance_study
import lending_study
import range_observation
import frontier_pair
import mainnet_readiness
import growth_economy
import native_row_economy
import threading
MAX_JSON = 2 * 1024 * 1024
DRAFT_ROOT = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"
STATIC = {
    "/explorer/control-center.css": ("explorer/control-center.css", "text/css; charset=utf-8"),
    "/explorer/modules/control-center.js": ("explorer/modules/control-center.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/transaction-view.js": ("explorer/modules/transaction-view.js", "text/javascript; charset=utf-8"),
    "/explorer/knowledge-history.html": ("chain/explorer/knowledge-history.html", "text/html; charset=utf-8"),
    "/explorer/knowledge-health.js": ("chain/explorer/knowledge-health.js", "text/javascript; charset=utf-8"),
    "/explorer/knowledge-evolution.js": ("chain/explorer/knowledge-evolution.js", "text/javascript; charset=utf-8"),
    "/explorer/knowledge-history.js": ("chain/explorer/knowledge-history.js", "text/javascript; charset=utf-8"),
    "/explorer/knowledge-history.css": ("chain/explorer/knowledge-history.css", "text/css; charset=utf-8"),
    "/explorer/celestial.html": ("chain/explorer/celestial.html", "text/html; charset=utf-8"),
    "/api/v1/celestial/wireframes": ("chain/x/pyramid/geometry/testdata/platonic_wireframes_v1.json", "application/json; charset=utf-8"),
    "/explorer/celestial-lab.js": ("chain/explorer/celestial-lab.js", "text/javascript; charset=utf-8"),
    "/explorer/temporal-view.js": ("chain/explorer/temporal-view.js", "text/javascript; charset=utf-8"),
    "/explorer/platonic-view.js": ("chain/explorer/platonic-view.js", "text/javascript; charset=utf-8"),
    "/explorer/celestial.js": ("chain/explorer/celestial.js", "text/javascript; charset=utf-8"),
    "/explorer/celestial.css": ("chain/explorer/celestial.css", "text/css; charset=utf-8"),
    "/api/v1/celestial/catalog": ("chain/x/pyramid/celestial/testdata/bright_stars_v1.json", "application/json; charset=utf-8"),
    "/api/v1/celestial/regions": ("chain/x/pyramid/celestial/data/constellation_names.dat", "text/plain; charset=utf-8"),
    "/explorer/events.html": ("chain/explorer/events.html", "text/html; charset=utf-8"),
    "/explorer/events.js": ("chain/explorer/events.js", "text/javascript; charset=utf-8"),
    "/explorer/creator-security.html": ("chain/explorer/creator-security.html", "text/html; charset=utf-8"),
    "/explorer/creator-security.js": ("chain/explorer/creator-security.js", "text/javascript; charset=utf-8"),
    "/api/v1/creator/security/demo": ("chain/explorer/creator-security-demo.json", "application/json; charset=utf-8"),
    "/explorer/tokenomics.html": ("chain/explorer/tokenomics.html", "text/html; charset=utf-8"),
    "/explorer/growth-economy.js": ("chain/explorer/growth-economy.js", "text/javascript; charset=utf-8"),
    "/explorer/tokenomics.js": ("chain/explorer/tokenomics.js", "text/javascript; charset=utf-8"),
    "/explorer/native-live.js": ("chain/explorer/native-live.js", "text/javascript; charset=utf-8"),
    "/explorer/native-review.js": ("chain/explorer/native-review.js", "text/javascript; charset=utf-8"),
    "/explorer/mathematical-knowledge.html": ("chain/explorer/mathematical-knowledge.html", "text/html; charset=utf-8"),
    "/explorer/mathematical-knowledge.js": ("chain/explorer/mathematical-knowledge.js", "text/javascript; charset=utf-8"),
    "/explorer/validator-monitor.html": ("chain/explorer/validator-monitor.html", "text/html; charset=utf-8"),
    "/explorer/validator-monitor.js": ("chain/explorer/validator-monitor.js", "text/javascript; charset=utf-8"),
    "/explorer/module-health.html": ("chain/explorer/module-health.html", "text/html; charset=utf-8"),
    "/explorer/module-health.js": ("chain/explorer/module-health.js", "text/javascript; charset=utf-8"),
    "/explorer/mainnet-readiness.html": ("chain/explorer/mainnet-readiness.html", "text/html; charset=utf-8"),
    "/explorer/mainnet-readiness.js": ("chain/explorer/mainnet-readiness.js", "text/javascript; charset=utf-8"),
    "/explorer/research-center.html": ("chain/explorer/research-center.html", "text/html; charset=utf-8"),
    "/explorer/research-center.js": ("chain/explorer/research-center.js", "text/javascript; charset=utf-8"),
    "/explorer/range-history.html": ("chain/explorer/range-history.html", "text/html; charset=utf-8"),
    "/explorer/range-history.js": ("chain/explorer/range-history.js", "text/javascript; charset=utf-8"),
    "/explorer/rarity.html": ("chain/explorer/rarity.html", "text/html; charset=utf-8"),
    "/explorer/rarity.js": ("chain/explorer/rarity.js", "text/javascript; charset=utf-8"),
    "/explorer/symmetry.html": ("chain/explorer/symmetry.html", "text/html; charset=utf-8"),
    "/explorer/symmetry.js": ("chain/explorer/symmetry.js", "text/javascript; charset=utf-8"),
    "/explorer/symmetry.css": ("chain/explorer/symmetry.css", "text/css; charset=utf-8"),
    "/explorer/subbatch.html": ("chain/explorer/subbatch.html", "text/html; charset=utf-8"),
    "/explorer/subbatch.js": ("chain/explorer/subbatch.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/slot-audit.js": ("explorer/modules/slot-audit.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/inpimage.js": ("explorer/modules/inpimage.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/vision.js": ("explorer/modules/vision.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/tripixel.js": ("explorer/modules/tripixel.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/image-lab.js": ("explorer/modules/image-lab.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/research-confirm.js": ("explorer/modules/research-confirm.js", "text/javascript; charset=utf-8"),
    "/explorer/ai.html": ("explorer/ai.html", "text/html; charset=utf-8"),
    "/explorer/ai.css": ("explorer/ai.css", "text/css; charset=utf-8"),
    "/explorer/modules/ai.js": ("explorer/modules/ai.js", "text/javascript; charset=utf-8"),
    "/explorer/": ("explorer/index.html", "text/html; charset=utf-8"),
    "/explorer/index.html": ("explorer/index.html", "text/html; charset=utf-8"),
    "/explorer/styles.css": ("explorer/styles.css", "text/css; charset=utf-8"),
    "/explorer/live.css": ("explorer/live.css", "text/css; charset=utf-8"),
    "/explorer/app.js": ("explorer/app.js", "text/javascript; charset=utf-8"),
    "/explorer/modules/research-path.js": ("explorer/modules/research-path.js", "text/javascript; charset=utf-8"),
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
        if path == "/api/v1/local-validator-monitor":
            self.reply_json(200,native_validator_monitor.inspect(verifier=self.server.validator_verifier));return
        if path == "/api/v1/module-health":
            def read_module(port, route):
                if (port, route) == (8001, "/api/v1/ai/studio"):
                    return {"coach": self.server.word_coach_enabled,
                            "visual": self.server.visual_memory_enabled,
                            "research": self.server.research_review_enabled,
                            "inbox": self.server.answer_inbox is not None}
                return self.server.reader(port, route)
            try:
                report = module_check.review(read_module, require_enabled=False)
                # Preserve uint64 versions exactly in the browser.
                report["sdk_module_versions"] = {k: str(v) for k, v in report["sdk_module_versions"].items()}
                report["observed_height"] = str(report["observed_height"])
                self.reply_json(200, report)
            except (OSError, EOFError, ValueError, TypeError, KeyError, AttributeError, http.client.HTTPException):
                self.reply_json(503, {"error": "local module observations unavailable"})
            return
        if path == "/api/v1/mainnet-readiness":
            try:self.reply_json(200,mainnet_readiness.inspect(self.server.root))
            except (OSError,ValueError,TypeError,KeyError,UnicodeError,subprocess.SubprocessError):self.reply_json(503,{"error":"local readiness review unavailable"})
            return
        if path == "/api/v1/frontier":
            # Pair two independently scoped local observations. An absent
            # or invalid source stays null; never upgrade its trust label.
            native=canonical=None
            if self.server.native_genesis_pin is not None:
                try:
                    doc=self.server.reader(27658,"/v1/monetary")
                    native=native_observation.inspect(doc,self.server.native_genesis_pin)
                    if self.server.native_verifier is not None:native=self.server.native_verifier.verify(doc,native)
                except (OSError,ValueError,TypeError,KeyError,AttributeError,http.client.HTTPException,subprocess.SubprocessError):
                    native=None
            if self.server.canonical_range_review is not None and self.server.range_gate.acquire(blocking=False):
                try:
                    canonical=range_observation.canonical_context(self.server.range_database,self.server.range_pin,review=self.server.canonical_range_review)
                except (OSError,ValueError,KeyError,TypeError,sqlite3.Error):
                    canonical=None
                finally:self.server.range_gate.release()
            try:self.reply_json(200,frontier_pair.pair(native,canonical))
            except (ValueError,TypeError,KeyError,AttributeError):self.reply_json(503,{"error":"frontier scope invalid"})
            return
        if path == "/api/v1/native/evm/receipt":
            if self.server.evm_receipt is None:
                self.reply_json(503, {"error":"archived EVM receipt not selected"});return
            try:
                self.reply_json(200,self.server.evm_receipt.read())
            except (OSError,ValueError,TypeError,KeyError,AttributeError,subprocess.SubprocessError):
                self.reply_json(503,{"error":"archived EVM receipt unavailable or invalid"})
            return
        if path == "/api/v1/native/monetary":
            if self.server.native_genesis_pin is None:
                self.reply_json(503, {"error":"native local source not selected"});return
            try:
                doc=self.server.reader(27658,"/v1/monetary")
                result=native_observation.inspect(doc,self.server.native_genesis_pin)
                if self.server.native_verifier is not None:result=self.server.native_verifier.verify(doc,result)
                self.reply_json(200,result)
            except (OSError,ValueError,TypeError,KeyError,AttributeError,http.client.HTTPException,subprocess.SubprocessError):
                self.reply_json(503,{"error":"native local evidence unavailable or invalid"})
            return
        if path in ("/", "/explorer"):
            self.send_response(302)
            self.send_header("Location", "/explorer/")
            self.send_header("Content-Length", "0")
            self.end_headers()
            return
        page = re.fullmatch(r"/api/v1/subbatch/after/([1-9][0-9]{0,18})", path)
        if path == "/api/v1/subbatch" or page:
            try:
                self.reply_json(200, self.server.batches.snapshot(
                    self.server.reader, after=int(page[1]) if page else None))
            except (OSError, EOFError, http.client.HTTPException, ValueError, TypeError,
                    KeyError, AttributeError, IndexError, OverflowError):
                self.reply_json(503, {"error": "ISBP observation unavailable"})
            return
        if path=="/api/v1/ranges/canonical":
            if self.server.canonical_range_review is None or not self.server.range_gate.acquire(blocking=False):
                self.reply_json(503,{"error":"canonical mathematical review disabled or busy"})
                return
            try:
                self.reply_json(200,range_observation.canonical_context(self.server.range_database,self.server.range_pin,review=self.server.canonical_range_review))
            except (OSError,ValueError,KeyError,TypeError,sqlite3.Error):
                self.reply_json(503,{"error":"canonical range review unavailable or invalid"})
            finally:
                self.server.range_gate.release()
            return
        extension = re.fullmatch(r"/api/v1/ranges/slot/([1-9][0-9]{0,19})", path)
        if extension:
            if self.server.range_database is None or not self.server.range_gate.acquire(blocking=False):
                self.reply_json(503, {"error":"range archive disabled or busy"})
                return
            try:
                self.reply_json(200, range_observation.inspect_slot(self.server.range_database,self.server.range_pin,int(extension.group(1))))
            except (OSError,ValueError,KeyError,TypeError,sqlite3.Error):
                self.reply_json(503, {"error":"range evidence unavailable or invalid"})
            finally:
                self.server.range_gate.release()
            return
        if path.startswith("/api/v1/transaction/"):
            txid=path.removeprefix("/api/v1/transaction/")
            if not transaction_observation.valid_hash(txid):
                self.reply_json(400,{"error":"invalid transaction hash"})
                return
            try:
                self.reply_json(200,transaction_observation.observe(self.server.reader,txid))
            except (OSError, EOFError, http.client.HTTPException, ValueError, TypeError, KeyError, AttributeError):
                self.reply_json(503,{"error":"transaction observation unavailable"})
            return
        if path.startswith("/api/v1/wallet/"):
            address=path.removeprefix("/api/v1/wallet/")
            if not wallet_observation.valid_address(address):
                self.reply_json(400,{"error":"invalid public account address"})
                return
            try:
                self.reply_json(200,wallet_observation.observe(self.server.reader,address))
            except (OSError, EOFError, http.client.HTTPException, ValueError, TypeError, KeyError, AttributeError):
                self.reply_json(503,{"error":"wallet observation unavailable"})
            return
        if path == "/api/v1/events":
            try:
                if self.server.event_database is None:
                    raise ValueError("event index disabled")
                self.reply_json(200, event_index.summary(self.server.event_database))
            except (OSError, ValueError, KeyError, TypeError, sqlite3.Error):
                self.reply_json(503, {"error": "event index unavailable"})
            return
        if path == "/api/v1/governance/demo":
            self.reply_json(200, {"governance":governance_study.demo(),"lending":lending_study.demo()})
            return
        if path == "/api/v1/tokenomics/growth":
            n=native_row_economy
            ordinals=sorted({1,1000000,1004004,1006009,7*n.e.BLOCKS_PER_YEAR,n.boundary(1),n.boundary(1)+1,
                             n.boundary(2),n.boundary(2)+1,250*n.e.BLOCKS_PER_YEAR,1000*n.e.BLOCKS_PER_YEAR})
            self.reply_json(200,growth_economy.study(ordinals,100000000*n.UNIT,1004004))
            return
        if path == "/api/v1/tokenomics/advanced":
            self.reply_json(200, economy_advanced.demo())
            return
        if path == "/api/v1/tokenomics/distribution":
            self.reply_json(200, economy_distribution.demo())
            return
        if path == "/api/v1/tokenomics":
            self.reply_json(200, economy_millennium.report())
            return
        if path == "/api/v1/reference":
            try:
                self.reply_json(200, reference(self.server.root))
            except (OSError, EOFError, ValueError, KeyError, TypeError):
                self.reply_json(503, {"error": "local production reference unavailable or invalid"})
            return
        if path == "/api/v1/ai/research-status":
            if self.headers.get_all("X-Inpinity-AI") != ["1"]:
                self.reply_json(403, {"error": "local AI request header required"})
                return
            if not self.server.research_review_enabled:
                self.reply_json(403, {"error": "local research review disabled"})
                return
            self.ai_query("research-status")
            return
        if path == "/api/v1/ai/answer-inbox":
            if self.headers.get_all("X-Inpinity-AI") != ["1"]:
                self.reply_json(403, {"error": "local AI request header required"})
                return
            try:
                inbox = self.server.answer_inbox
                self.reply_json(200, {"enabled": inbox is not None,
                                      "answers": inbox.list() if inbox else []})
            except (OSError, ValueError, sqlite3.Error):
                self.reply_json(503, {"error": "private answer inbox unavailable"})
            return
        if path == "/api/v1/ai/vault-demo":
            if self.headers.get_all("X-Inpinity-AI") != ["1"]:
                self.reply_json(403, {"error": "local AI request header required"})
                return
            self.reply_json(200, reward_sim.demo())
            return
        if path in ("/api/v1/ai/studio", "/api/v1/ai/chain-check"):
            if self.headers.get_all("X-Inpinity-AI") != ["1"]:
                self.reply_json(403, {"error": "local AI request header required"})
                return
            if path.endswith("/studio"):
                self.reply_json(200, {
                    "coach": self.server.word_coach_enabled,
                    "visual": self.server.visual_memory_enabled,
                    "research": self.server.research_review_enabled,
                    "inbox": self.server.answer_inbox is not None,
                })
                return
            snapshots = {}

            def read(name):
                if name == "reference":
                    return reference(self.server.root)
                snapshots[name] = self.server.reader(*ROUTES["/api/v1/" + name])
                return snapshots[name]

            try:
                local_check.check_chain(read)
                sync = snapshots["status"]["result"]["sync_info"]
                report = {"height": str(sync["latest_block_height"]),
                          "validators": int(snapshots["validators"]["result"]["total"]),
                          "slots": int(snapshots["genesis"]["slot_count"])}
            except local_check.CheckError:
                self.reply_json(409, {"error": "chain check failed"})
            except (OSError, EOFError, http.client.HTTPException, ValueError, TypeError, KeyError, OverflowError):
                self.reply_json(503, {"error": "chain or reference unavailable"})
            else:
                self.reply_json(200, report)
            return
        if path in ("/api/v1/ai/integrate", "/api/v1/ai/memory", "/api/v1/ai/audit", "/api/v1/ai/curiosity", "/api/v1/ai/contextual-questions"):
            if self.headers.get_all("X-Inpinity-AI") != ["1"]:
                self.reply_json(403, {"error": "local AI request header required"})
                return
            self.ai_query(path.rsplit("/", 1)[-1])
            return
        if path.startswith("/api/v1/audit/"):
            try:
                status, result = self.server.audit.read(path.removeprefix("/api/v1/audit/"), self.server, DRAFT_ROOT)
                if len(json.dumps(result)) > 32768:
                    raise ValueError("audit response too large")
            except (OSError, EOFError, ValueError, TypeError, KeyError, http.client.HTTPException):
                self.reply_json(502, {"error": "audit source unavailable or inconsistent"})
                return
            self.reply_json(status, result)
            return
        slot = re.fullmatch(r"/api/v1/rarity/slot/(0|[1-9][0-9]{0,5})", path)
        search = re.fullmatch(r"/api/v1/rarity/search/(normal|notable|rare|ultra-rare|all)/(all|AXIS_ANCHOR|PI_MIRROR|PHI_MIRROR|PI_PHI_MATCH|KNOWN_PATTERN|EDGE_SLOT|CONSECUTIVE_MATCH|CROSS_CONSTANT_RUN)/(0|[1-9][0-9]{0,2})/(0|[1-9][0-9]{0,2})/(0|[1-9][0-9]{0,5})", path)
        if path == "/api/v1/rarity/census" or slot or search:
            target = "/inpinity/pyramid/v1/rarity"
            if slot:
                target += "?index=" + slot[1]
            elif search:
                if not 0 <= int(search[3]) <= int(search[4]) <= 225:
                    self.reply_json(400, {"error": "invalid score range"})
                    return
                target += ("/search?tier=" + search[1] + "&feature=" + search[2]
                           + "&min=" + search[3] + "&max=" + search[4] + "&start=" + search[5])
            else:
                target += "/census"
            try:
                data = self.server.reader(1317, target)
            except (OSError, ValueError, http.client.HTTPException):
                self.reply_json(502, {"error": "rarity unavailable"})
                return
            self.reply_json(200, data)
            return
        match = re.fullmatch(r"/api/v1/symmetry/row/([1-9][0-9]{0,3})", path)
        if path == "/api/v1/symmetry/census" or match:
            if match and int(match[1]) > 1000:
                self.reply_json(400, {"error": "row outside Genesis"})
                return
            target = "/inpinity/pyramid/v1/symmetry"
            target += "?row=" + match[1] if match else "/census"
            try:
                data = self.server.reader(1317, target)
            except (OSError, ValueError, http.client.HTTPException):
                self.reply_json(502, {"error": "symmetry unavailable"})
                return
            self.reply_json(200, data)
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
            if relative == "explorer/index.html":
                # Only this loopback bridge serves the drill viewer.
                link = b'<a href="./ai.html">AI Studio</a>'
                data = data.replace(link, link + b'<a href="./celestial.html">Celestial</a><a href="./knowledge-history.html">Knowledge History</a><a href="./subbatch.html">Sub-batches</a><a href="./symmetry.html">Symmetry</a><a href="./rarity.html">Rarity</a><a href="./tokenomics.html">Tokenomics</a><a href="./creator-security.html">Creator Security</a><a href="./events.html">Events</a>', 1)
            self.respond(200, data, kind)
            return
        self.reply_json(404, {"error": "route not allowed"})

    def ai_query(self, operation, data=None):
        try:
            ai_bridge.arguments(operation, data)
        except ValueError:
            self.reply_json(400, {"error": "invalid AI query"})
            return
        try:
            result = self.server.ai_reader(self.server.root, operation, data)
            if operation == "contextual-questions" and result.get("kind") == "inpinity-contextual-questions":
                result = answer_inbox.annotate(result)
        except RuntimeError:
            self.reply_json(429, {"error": "AI busy"})
            return
        except (OSError, ValueError, subprocess.SubprocessError) as exc:
            if operation in ("visual-memory","coach-archive") and isinstance(exc, ValueError):
                self.reply_json(400, {"error": "invalid local request"})
                return
            self.reply_json(503, {"error": "local AI unavailable or invalid"})
            return
        self.reply_json(200, result)

    def reject_write(self):
        self.reply_json(405, {"error": "read-only bridge"})

    def do_POST(self) -> None:
        research_route = self.path in ("/api/v1/ai/research-show", "/api/v1/ai/research-review", "/api/v1/ai/research-words", "/api/v1/ai/research-scan", "/api/v1/ai/research-discover", "/api/v1/ai/research-register-status", "/api/v1/ai/research-register-next", "/api/v1/ai/research-register-show", "/api/v1/ai/research-register-catalog", "/api/v1/ai/research-word-network", "/api/v1/ai/research-word-dna", "/api/v1/ai/research-decoder", "/api/v1/ai/research-word-answer-status", "/api/v1/ai/research-word-answer-submit", "/api/v1/ai/research-word-preflight", "/api/v1/ai/research-word-review-status", "/api/v1/ai/research-word-review-decide", "/api/v1/ai/research-word-lesson-preview", "/api/v1/ai/research-word-reward-preview", "/api/v1/ai/research-word-reward-status", "/api/v1/ai/research-control")
        coach_route = self.path in ("/api/v1/ai/coach", "/api/v1/ai/coach-confirm",
                                    "/api/v1/ai/coach-discover", "/api/v1/ai/coach-reading", "/api/v1/ai/coach-archive")
        visual_route = self.path == "/api/v1/ai/visual-memory"
        celestial_route = self.path == "/api/v1/ai/celestial-lab"
        if celestial_route:
            pass  # fixed read-only computation, same-origin checks below
        elif visual_route:
            if not self.server.visual_memory_enabled:
                self.reject_write()
                return
        elif coach_route:
            if not self.server.word_coach_enabled:
                self.reject_write()
                return
        elif research_route:
            if not self.server.research_review_enabled:
                self.reject_write()
                return
        elif self.path not in ("/api/v1/ai/pyramid-lab", "/api/v1/ai/ask", "/api/v1/ai/answer-inbox", "/api/v1/ai/answer-review", "/api/v1/ai/followup-reply") or (self.path not in ("/api/v1/ai/ask", "/api/v1/ai/pyramid-lab") and self.server.answer_inbox is None):
            self.reject_write()
            return
        port = self.server.server_address[1]
        hosts = self.headers.get_all("Host")
        if (hosts not in ([f"127.0.0.1:{port}"], [f"localhost:{port}"])
                or self.headers.get_all("Origin") != ["http://" + hosts[0]]
                or self.headers.get_all("X-Inpinity-AI") != ["1"]):
            self.reply_json(403, {"error": "same-origin local AI request required"})
            return
        sizes = self.headers.get_all("Content-Length") or []
        if (self.headers.get_all("Transfer-Encoding") or len(sizes) != 1
                or not sizes[0].isascii() or not sizes[0].isdigit()
                or len(sizes[0]) > 5 or not 1 <= int(sizes[0]) <= ai_bridge.MAX_BODY
                or self.headers.get_content_type() != "application/json"):
            self.reply_json(400, {"error": "bounded JSON body required"})
            return
        self.connection.settimeout(5)
        try:
            data = json.loads(self.rfile.read(int(sizes[0])))
        except (OSError, ValueError):
            self.reply_json(400, {"error": "invalid JSON body"})
            return
        if research_route or coach_route or visual_route or celestial_route:
            self.ai_query(self.path.rsplit("/", 1)[-1], data)
            return
        if self.path in ("/api/v1/ai/answer-review", "/api/v1/ai/followup-reply"):
            try:
                is_reply = self.path == "/api/v1/ai/followup-reply"
                uid = followup_dialogue.validate(data)["answer_id"] if is_reply else answer_review.validate_request(data)
                matches = [r for r in self.server.answer_inbox.list() if r.get("id") == uid]
                if len(matches) != 1:
                    self.reply_json(404, {"error": "answer not found"})
                    return
                report = self.server.ai_reader(self.server.root, "contextual-questions", None)
                if is_reply:
                    result = followup_dialogue.submit(self.server.answer_inbox, matches[0], report, data)
                else:
                    result = followup_dialogue.view(self.server.answer_inbox, matches[0], report)
            except ValueError:
                self.reply_json(400, {"error": "invalid answer review"})
                return
            except RuntimeError:
                self.reply_json(429, {"error": "AI busy"})
                return
            except (OSError, KeyError, TypeError, sqlite3.Error, subprocess.SubprocessError):
                self.reply_json(503, {"error": "local review unavailable"})
                return
            self.reply_json(200, result)
            return
        if self.path == "/api/v1/ai/answer-inbox":
            try:
                data = answer_inbox.validate(data)
                report = self.server.ai_reader(self.server.root, "contextual-questions", None)
                record = self.server.answer_inbox.submit(data, report)
            except ValueError:
                self.reply_json(409, {"error": "invalid, changed or previously submitted answer; reload questions"})
                return
            except RuntimeError:
                self.reply_json(429, {"error": "AI busy"})
                return
            except (OSError, KeyError, TypeError, sqlite3.Error, subprocess.SubprocessError):
                self.reply_json(503, {"error": "local answer inbox or AI unavailable"})
                return
            self.reply_json(200, record)
            return
        self.ai_query("pyramid-lab" if self.path == "/api/v1/ai/pyramid-lab" else "ask", data)

    do_PUT = do_PATCH = do_DELETE = do_OPTIONS = reject_write


class Server(ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self, port: int = 8000, root: Path = ROOT, reader=upstream, ai_reader=ai_bridge.run, inbox=None, research_review_enabled=False, word_coach_enabled=False, visual_memory_enabled=False, event_database=None, range_database=None, range_pin=None, native_genesis_pin=None, native_verifier=None, native_verifier_pin=None, canonical_range_review=False, validator_verifier=None, validator_verifier_pin=None, validator_genesis_pin=None, evm_receipt=None):
        if (native_verifier is None)!=(native_verifier_pin is None):raise ValueError("verifier path and pin must be paired")
        self.native_verifier=native_observation.LocalVerifier(native_verifier,native_verifier_pin,native_genesis_pin) if native_verifier is not None else None
        if native_genesis_pin is not None and not re.fullmatch(r"[a-f0-9]{64}",native_genesis_pin):raise ValueError("invalid native Genesis pin")
        self.native_genesis_pin=native_genesis_pin
        supplied=(validator_verifier,validator_verifier_pin,validator_genesis_pin)
        if any(x is not None for x in supplied) and not all(x is not None for x in supplied):raise ValueError("validator verifier, binary and Genesis pins required together")
        self.validator_verifier=native_validator_monitor.FixedSetVerifier(*supplied) if all(x is not None for x in supplied) else None
        self.evm_receipt=evm_receipt
        self.visual_memory_enabled = visual_memory_enabled is True
        self.word_coach_enabled = word_coach_enabled is True
        self.root = root.resolve()
        self.audit = slot_audit.Audit()
        self.batches = live_batches.Observer()
        self.event_database = event_database
        if (range_database is None)!=(range_pin is None):raise ValueError("range database and pin must be paired")
        self.range_database=range_database
        self.range_pin=range_pin
        self.range_gate=threading.Lock()
        self.canonical_range_review=None
        if canonical_range_review:
            if range_database is None:raise ValueError("canonical review requires a pinned registry")
            from canonical_digits import verify_registry
            self.canonical_range_review=verify_registry(range_database,range_pin)
        self.reader = reader
        self.ai_reader = ai_reader
        self.answer_inbox = inbox
        self.research_review_enabled = research_review_enabled is True
        super().__init__(("127.0.0.1", port), Handler)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=8000)
    parser.add_argument("--enable-answer-inbox", action="store_true", help="allow private local answer submissions, no learning or payments")
    parser.add_argument("--enable-research-review", action="store_true", help="allow local archived research reads and explicit review decisions")
    parser.add_argument("--enable-word-coach", action="store_true",
                        help="allow local calculations and explicitly confirmed personal lessons")
    parser.add_argument("--enable-visual-memory", action="store_true",
                        help="save local image descriptors and reviewed notes in private SQLite")
    parser.add_argument("--event-database", type=Path, default=event_index.DEFAULT_DB)
    parser.add_argument("--range-database",type=Path)
    parser.add_argument("--range-pin")
    parser.add_argument("--canonical-range-review",action="store_true",help="recompute pinned Pi/Phi registry at startup; local study only")
    parser.add_argument("--native-genesis-pin",help="explicit opt-in to isolated native local evidence")
    parser.add_argument("--native-verifier",type=Path,help="optional separately pinned checkpointverify executable")
    parser.add_argument("--native-verifier-pin")
    parser.add_argument("--validator-verifier",type=Path,help="optional fixed-set validator proof verifier")
    parser.add_argument("--validator-verifier-pin")
    parser.add_argument("--validator-genesis-pin")
    parser.add_argument("--evm-proof-dir",type=Path,help="read one archived disposable EVM proof")
    parser.add_argument("--evm-genesis-pin")
    parser.add_argument("--evm-tx-hash")
    parser.add_argument("--evm-verifier",type=Path)
    parser.add_argument("--evm-verifier-pin")
    args = parser.parse_args()
    evidence=(args.evm_proof_dir,args.evm_genesis_pin,args.evm_tx_hash,args.evm_verifier,args.evm_verifier_pin)
    if any(x is not None for x in evidence) and not all(x is not None for x in evidence):
        parser.error("EVM proof directory, Genesis pin, transaction hash, verifier and verifier pin are required together")
    evm_receipt=evm_candidate_observation.ArchivedReceipt(*evidence) if all(x is not None for x in evidence) else None
    with Server(args.port, evm_receipt=evm_receipt, validator_verifier=args.validator_verifier, validator_verifier_pin=args.validator_verifier_pin, validator_genesis_pin=args.validator_genesis_pin, event_database=args.event_database, range_database=args.range_database, range_pin=args.range_pin, canonical_range_review=args.canonical_range_review, native_genesis_pin=args.native_genesis_pin, native_verifier=args.native_verifier, native_verifier_pin=args.native_verifier_pin, inbox=answer_inbox.default() if args.enable_answer_inbox else None,
                research_review_enabled=args.enable_research_review,
                word_coach_enabled=args.enable_word_coach, visual_memory_enabled=args.enable_visual_memory) as server:
        print(f"INPINITY Explorer: http://127.0.0.1:{server.server_port}/explorer/", flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            print("Explorer stopped.")


if __name__ == "__main__":
    main()
