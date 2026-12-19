"""Read-only local Explorer/Chain/AI acceptance check (Python stdlib)."""
from __future__ import annotations

import argparse
import base64
import http.client
import json
import time

HOST = "127.0.0.1"
LIMIT = 2 * 1024 * 1024
ROOT = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356"


class CheckError(Exception):
    pass


class Client:
    def __init__(self, port=8000, wait=60):
        self.port = port
        self.wait = wait

    def get(self, route, data=None):
        path = "/api/v1/" + route
        deadline = time.monotonic() + self.wait
        headers = {"X-Inpinity-AI": "1", "Accept": "application/json"}
        body = None
        if data is not None:
            headers.update({"Origin": f"http://{HOST}:{self.port}",
                            "Content-Type": "application/json"})
            body = json.dumps(data).encode("utf-8")
        while True:
            remaining = max(0.1, deadline - time.monotonic())
            conn = http.client.HTTPConnection(HOST, self.port, timeout=min(45, remaining))
            try:
                conn.request("GET" if body is None else "POST", path,
                             body=body, headers=headers)
                response = conn.getresponse()
                if response.status == 200:
                    raw = response.read(LIMIT + 1)
                    if len(raw) > LIMIT:
                        raise CheckError(f"{path}: response too large")
                    payload = json.loads(raw)
                    if not isinstance(payload, dict) or payload.get("error") is not None:
                        raise CheckError(f"{path}: invalid response")
                    return payload
                # Only the acceptance check's read-only AI operations may
                # retry the bridge's nonblocking busy response. No write retries.
                if response.status == 429 and route in ("ai/memory", "ai/audit", "ai/ask"):
                    reason = "HTTP 429; AI busy (another request is running)"
                elif response.status in (502, 503):
                    reason = f"HTTP {response.status}"
                else:
                    raise CheckError(f"{path}: HTTP {response.status}; check Explorer version")
            except (OSError, http.client.HTTPException) as exc:
                reason = type(exc).__name__
            finally:
                conn.close()
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise CheckError(f"{path}: not ready ({reason})")
            time.sleep(min(2, remaining))
            if time.monotonic() >= deadline:
                raise CheckError(f"{path}: not ready ({reason})")


def require(condition, label):
    if not condition:
        raise CheckError(label)


def hexhash(value):
    raw = base64.b64decode(value, validate=True)
    require(len(raw) == 32, "invalid SHA-256 length")
    return raw.hex()


def check_chain(get):
    status = get("status")["result"]
    sync = status["sync_info"]
    require(status["node_info"]["network"] == "inpinity-pyramid-1", "wrong chain")
    require(sync["catching_up"] is False, "node still catching up")
    height = int(sync["latest_block_height"])
    require(height > 0, "no committed blocks")
    g, r = get("genesis"), get("reference")
    require(int(g["complete_rows"]) == int(r["complete_rows"]) == 1000, "row mismatch")
    require(int(g["slot_count"]) == int(r["slot_count"]) == 1000000, "slot mismatch")
    require(hexhash(g["genesis_slot_root"]) == r["draft_genesis_slot_root"] == ROOT,
            "genesis root mismatch")
    for seq, expected in (("pi", "1415926535"), ("phi", "6180339887")):
        require(int(g[f"{seq}_digits_length"]) == int(r["stored_digits_length"]) == 999999,
                f"{seq}: length mismatch")
        require(hexhash(g[f"{seq}_digits_sha256"]) == r[f"{seq}_stored_sha256"],
                f"{seq}: prefix hash mismatch")
        digits = get(f"digits/{seq}")
        require(digits["sequence"] == seq and int(digits["start_index"]) == 0
                and digits["digits"] == r[f"{seq}_first_10"] == expected,
                f"{seq}: digit mismatch")
    v = get("validators")["result"]
    require(int(v["total"]) >= 1, "no validators reported")
    return f"height={height}, slots=1000000, validators={v['total']}, reference matched"


def check_ai(get):
    memory = get("ai/memory")
    before = get("ai/audit")
    require(memory["kind"] == "inpinity-memory-pyramid", "unexpected memory report")
    require(memory["lesson_version"] == before["version"]
            and memory["lesson_head"] == before["head"], "memory/audit head mismatch")
    network = before.get("network")
    if network is not None:
        require(memory["link_version"] == network["version"]
                and memory["link_head"] == network["head"], "memory/link head mismatch")
    answer = get("ai/ask", {"language": "de", "word": "Maus",
                            "sentence": "Die Maus frisst Käse."})
    require("answer" in answer and isinstance(answer.get("reason"), str)
            and answer.get("head") == before["head"], "invalid or stale AI response")
    candidates = answer["dictionary"]["candidates"]
    require(isinstance(candidates, list) and bool(candidates), "no dictionary candidates")
    after = get("ai/audit")
    require(before["version"] == after["version"] and before["head"] == after["head"]
            and before.get("network") == after.get("network"), "AI memory changed during query")
    return (f"lessons={before['version']}, contexts={before['contexts']}, "
            f"candidates={len(candidates)}, memory unchanged")


def run(get, sections=("chain", "ai"), emit=print):
    failed = False
    for name in sections:
        emit(f"========== {name.upper()} ==========")
        try:
            detail = {"chain": check_chain, "ai": check_ai}[name](get)
        except (CheckError, ValueError, KeyError, TypeError, OSError) as exc:
            emit(f"FAIL {name}: {exc}")
            failed = True
        else:
            emit(f"PASS {name}: {detail}")
    emit("INPINITY SYSTEM CHECK: " + ("FAIL" if failed else "PASS"))
    return int(failed)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=8000)
    parser.add_argument("--wait", type=int, default=60, help="readiness retry window per request (seconds)")
    parser.add_argument("--only", choices=("chain", "ai"))
    args = parser.parse_args()
    if not 1 <= args.port <= 65535 or not 1 <= args.wait <= 300:
        parser.error("port or wait out of range")
    client = Client(args.port, args.wait)
    return run(client.get, (args.only,) if args.only else ("chain", "ai"))


if __name__ == "__main__":
    raise SystemExit(main())
