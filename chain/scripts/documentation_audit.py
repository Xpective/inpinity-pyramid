"""Read-only inventory of every Git-tracked Markdown document and canonical idea ID.

This checks coverage and structural drift, not semantic correctness or implementation.
Run from a checkout with Git available; no network or private local files are read.
"""
from __future__ import annotations

import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[2]
INDEX = "docs/DOCUMENTATION_INDEX.md"
NUMBERED = r"^(\d+)(?:[–—-](\d+))?\.\s"
HEADING = r"^### (\d+)\.\s"
TABLE = r"^\|\s*(\d+)\s*\|"
CATALOGS = (
    ("docs/IDEENKATALOG.md", 1, 294, NUMBERED, "## Verbindliche Priorität"),
    ("docs/IDEENKATALOG_ERWEITERUNG_295-350.md", 295, 350, NUMBERED, None),
    ("docs/IDEENKATALOG_ERWEITERUNG_351-353.md", 351, 353, HEADING, None),
    ("docs/IDEENKATALOG_ERWEITERUNG_354-371.md", 354, 371, HEADING, None),
    ("docs/PYRAMID_MODULE_OPTIMIZATION_372-384.md", 372, 384, r"^### (\d+)\s+[–—-]", None),
    ("docs/IDEENKATALOG_ERWEITERUNG_385-391.md", 385, 391, HEADING, None),
    ("docs/IDEENKATALOG_ERWEITERUNG_392-393.md", 392, 393, HEADING, None),
    ("docs/RESTART_EVIDENCE_V1.md", 394, 394, HEADING, None),
    ("docs/PYRAMID_PROOF_ENGINE_V1.md", 395, 395, HEADING, None),
    ("docs/GENESIS_GUARD_V1.md", 396, 396, HEADING, None),
    ("docs/BLOCK_SLOT_STUDY_V1.md", 397, 397, HEADING, None),
    ("docs/CREATOR_REGISTRY_V1.md", 398, 398, HEADING, None),
    ("docs/INPI_ECONOMY_ENGINE_V1.md", 399, 399, HEADING, None),
    ("docs/NATIVE_TOKENFACTORY_V1.md", 400, 400, HEADING, None),
    ("docs/CREATOR_ASSURANCE_V1.md", 401, 401, HEADING, None),
    ("docs/PYRAMID_TRANSPORT_INTEGRATION_V1.md", 402, 406, HEADING, None),
    ("docs/APP_RECOVERY_V1.md", 407, 412, HEADING, None),
    ("docs/CREATOR_REGISTRY_MODEL_V1.md", 413, 415, HEADING, None),
    ("docs/CITIZEN_VALIDATOR_STUDY_V1.md", 416, 421, HEADING, None),
    ("docs/VALIDATOR_WINDOW_V1.md", 422, 424, HEADING, None),
    ("docs/VALIDATOR_PROFILE_V1.md", 425, 427, HEADING, None),
)
AI_CITIZEN = "docs/AI_CITIZEN_IDEAS_001-072.md"
GOVERNANCE = "docs/PLURAL_GOVERNANCE_MILLENNIUM_ROADMAP.md"
SOLIDARITY = "docs/HUMANITY_SOLIDARITY_FUND_V1.md"
AI_MASTER = "docs/INPINITY_AI_MASTERPLAN.md"
DECISIONS = "docs/OPEN_DECISIONS.md"
MATRIX = "docs/IDEA_TRACEABILITY_MATRIX.md"
SUPPLEMENT = "docs/IDEENKATALOG_ERWEITERUNG_392-393.md"
PRODUCTION_MASTER = "docs/CRITICAL_PRODUCTION_MASTERPLAN_V1.md"
LIQUIDITY_REQUIREMENTS = "docs/INPI_CONTRIBUTOR_LIQUIDITY_WAVES_V1.md"
CREATOR_REQUIREMENTS = "docs/INPI_CREATOR_ATTRACTIVENESS_V1.md"
PRODUCTION_GATES = [f"F{i}.{j}" for i in range(1,7) for j in range(1,5)] + [
    f"H{i}.{j}" for i in range(1,11) for j in range(1,8)]


def git(root, *args):
    return subprocess.check_output(["git", "-C", str(root), *args])


def tracked_markdown(root):
    paths = git(root, "ls-files", "-z").decode("utf-8").split("\0")
    return sorted({p for p in paths if p.lower().endswith(".md")})


def read_markdown(root, paths):
    documents, manifest = {}, []
    for name in paths:
        path = root / name
        if not path.is_file() or path.is_symlink() or not path.resolve().is_relative_to(root.resolve()):
            raise ValueError(f"Not a regular in-repository document: {name}")
        raw = path.read_bytes()
        content = raw.decode("utf-8")
        documents[name] = content
        manifest.append({"path": name, "sha256": hashlib.sha256(raw).hexdigest(),
                         "bytes": len(raw), "headings": len(re.findall(r"^#{1,6}\s", content, re.M))})
    return documents, manifest


def numeric_ids(content, pattern, stop=None):
    if stop:
        if stop not in content:
            raise ValueError(f"Missing catalog boundary: {stop}")
        content = content.split(stop, 1)[0]
    ids = []
    for match in re.finditer(pattern, content, re.M):
        start = int(match[1])
        end = int(match[2]) if match.lastindex == 2 and match[2] else start
        if not 1 <= start <= end <= 10000:
            raise ValueError("Invalid idea ID range")
        ids.extend(range(start, end + 1))
    return ids


def coverage(label, actual, expected, problems):
    counts = Counter(actual)
    missing = sorted(set(expected) - counts.keys())
    extra = sorted(counts.keys() - set(expected))
    duplicate = sorted(k for k, v in counts.items() if v > 1)
    if missing or extra or duplicate:
        problems.append({"source": label, "missing": missing, "extra": extra, "duplicate": duplicate})


def original_backlog(markdown):
    """Report evidence recorded in the historical matrix, never deployment status."""
    labels = {"✓ Teilziel": "milestone", "◐ Teilstand": "partial", "—": "unmarked"}
    rows = []
    for line in markdown.splitlines():
        if not re.match(TABLE, line):
            continue
        fields = [part.strip() for part in line.strip().strip("|").split("|")]
        if len(fields) != 7 or fields[6] not in labels:
            raise ValueError(f"Unknown matrix format or evidence at idea {fields[0]}")
        rows.append({"id": int(fields[0]), "idea": fields[1], "scope": fields[2],
                     "evidence": labels[fields[6]], "path": fields[4], "next": fields[5]})
    return rows


def unfenced_lines(markdown):
    """Yield original line numbers and text outside Markdown fenced examples."""
    fence = None
    for line, text in enumerate(markdown.splitlines(), 1):
        if fence:
            if re.fullmatch(r" {0,3}" + re.escape(fence[0]) + "{" + str(len(fence)) + r",}\s*", text):
                fence = None
            continue
        start = re.match(r" {0,3}(`{3,}|~{3,})", text)
        if start:
            fence = start[1]
            continue
        yield line, text


def checklist(documents):
    """Inventory Markdown task lines, including historical lists, outside fenced examples."""
    states = {"x": "checked", " ": "open", "~": "partial"}
    for path in sorted(documents):
        for line, text in unfenced_lines(documents[path]):
            task = re.match(r"^\s*(?:[-*+]|\d+[.)])\s+\[([ xX~])\]\s+(.+)$", text)
            if task:
                yield dict(path=path, line=line, status=states[task[1].lower()], text=task[2])


def production_gates(markdown):
    """Single F/H inventory for documentation and readiness; not acceptance."""
    rows = {}
    for task in checklist({PRODUCTION_MASTER: markdown}):
        match = re.match(r"^\*\*([FH][0-9]+\.[0-9]+)\s+[–—-]\s+", task["text"])
        if not match:
            continue
        gate = match[1]
        if gate not in PRODUCTION_GATES or gate in rows:
            raise ValueError("Duplicate or unexpected production gate: "+gate)
        if task["status"] not in ("open", "checked"):
            raise ValueError("Unsupported production gate marker: "+gate)
        rows[gate] = {"id":gate, "document_checked":task["status"]=="checked",
                      "acceptance_verified":False}
    if set(rows) != set(PRODUCTION_GATES):
        raise ValueError("Missing production gates: "+", ".join(sorted(set(PRODUCTION_GATES)-set(rows))))
    return [rows[k] for k in PRODUCTION_GATES]


def economic_requirements(documents, problems):
    """Verify canonical requirement IDs, not implementation or release acceptance."""
    def table_ids(path, pattern):
        return [match[1] for _, line in unfenced_lines(documents.get(path, ""))
                if (match := re.match(pattern, line))]

    liquidity = table_ids(LIQUIDITY_REQUIREMENTS, r"^\|\s*(L\d+)\s*\|")
    vault = [match[1] for task in checklist(
        {LIQUIDITY_REQUIREMENTS: documents.get(LIQUIDITY_REQUIREMENTS, "")})
        if (match := re.match(r"^\*\*(LV\d+)\s+[–—-]\s+", task["text"]))]
    creator = table_ids(CREATOR_REQUIREMENTS, r"^\|\s*(CA\d+)(?=\s|\|)")
    creator_matrix = table_ids(MATRIX, r"^\|\s*(CA\d+)\s*\|")
    for label, ids, prefix, count in (
        (LIQUIDITY_REQUIREMENTS + " L", liquidity, "L", 20),
        (LIQUIDITY_REQUIREMENTS + " LV", vault, "LV", 49),
        (CREATOR_REQUIREMENTS, creator, "CA", 22),
        (MATRIX + " CA", creator_matrix, "CA", 22),
    ):
        coverage(label, ids, [f"{prefix}{n:02}" for n in range(1, count + 1)], problems)
    return {"liquidity_ids": len(set(liquidity)), "vault_ids": len(set(vault)),
            "creator_ids": len(set(creator)), "creator_matrix_ids": len(set(creator_matrix))}


def audit(documents):
    problems = []
    counts = {}
    listed = re.findall(r"^\s*-\s+\[([^\]\n]+\.md)\]\(", documents[INDEX], re.M | re.I)
    coverage(INDEX, listed, documents, problems)
    for path, first, last, pattern, stop in CATALOGS:
        ids = numeric_ids(documents[path], pattern, stop)
        coverage(path, ids, range(first, last + 1), problems)
        counts[path] = len(set(ids))
    coverage(MATRIX, numeric_ids(documents[MATRIX], TABLE), range(1, 392), problems)
    coverage(SUPPLEMENT + " traceability", numeric_ids(documents[SUPPLEMENT], TABLE), range(392, 394), problems)
    coverage("docs/RESTART_EVIDENCE_V1.md traceability",
             numeric_ids(documents["docs/RESTART_EVIDENCE_V1.md"], TABLE), [394], problems)
    coverage("docs/PYRAMID_PROOF_ENGINE_V1.md traceability",
             numeric_ids(documents["docs/PYRAMID_PROOF_ENGINE_V1.md"], TABLE), [395], problems)
    coverage("docs/GENESIS_GUARD_V1.md traceability",
             numeric_ids(documents["docs/GENESIS_GUARD_V1.md"], TABLE), [396], problems)
    coverage("docs/BLOCK_SLOT_STUDY_V1.md traceability",
             numeric_ids(documents["docs/BLOCK_SLOT_STUDY_V1.md"], TABLE), [397], problems)
    coverage("docs/CREATOR_REGISTRY_V1.md traceability",
             numeric_ids(documents["docs/CREATOR_REGISTRY_V1.md"], TABLE), [398], problems)
    coverage("docs/INPI_ECONOMY_ENGINE_V1.md traceability",
             numeric_ids(documents["docs/INPI_ECONOMY_ENGINE_V1.md"], TABLE), [399], problems)
    coverage("docs/NATIVE_TOKENFACTORY_V1.md traceability",
             numeric_ids(documents["docs/NATIVE_TOKENFACTORY_V1.md"], TABLE), [400], problems)
    coverage("docs/CREATOR_ASSURANCE_V1.md traceability",
             numeric_ids(documents["docs/CREATOR_ASSURANCE_V1.md"], TABLE), [401], problems)
    coverage("docs/PYRAMID_TRANSPORT_INTEGRATION_V1.md traceability",
             numeric_ids(documents["docs/PYRAMID_TRANSPORT_INTEGRATION_V1.md"], TABLE), range(402, 407), problems)
    coverage("docs/APP_RECOVERY_V1.md traceability",
             numeric_ids(documents["docs/APP_RECOVERY_V1.md"], TABLE), range(407, 413), problems)
    coverage("docs/CREATOR_REGISTRY_MODEL_V1.md traceability",
             numeric_ids(documents["docs/CREATOR_REGISTRY_MODEL_V1.md"], TABLE), range(413, 416), problems)
    coverage("docs/CITIZEN_VALIDATOR_STUDY_V1.md traceability",
             numeric_ids(documents["docs/CITIZEN_VALIDATOR_STUDY_V1.md"], TABLE), range(416, 422), problems)
    coverage("docs/VALIDATOR_WINDOW_V1.md traceability",
             numeric_ids(documents["docs/VALIDATOR_WINDOW_V1.md"], TABLE), range(422, 425), problems)
    coverage("docs/VALIDATOR_PROFILE_V1.md traceability",
             numeric_ids(documents["docs/VALIDATOR_PROFILE_V1.md"], TABLE), range(425, 428), problems)
    governance = re.findall(r"^\|\s*(GOV-\d{3})\s*\|", documents[GOVERNANCE], re.M)
    coverage(GOVERNANCE, governance, [f"GOV-{n:03}" for n in range(1, 61)], problems)
    solidarity = re.findall(r"^\|\s*(GOV-\d{3})\s*\|", documents[SOLIDARITY], re.M)
    coverage(SOLIDARITY, solidarity, [f"GOV-{n:03}" for n in range(61, 71)], problems)
    citizen = re.findall(r"^\|\s*(AIC-\d{3})\s*\|", documents[AI_CITIZEN], re.M)
    coverage(AI_CITIZEN, citizen, [f"AIC-{n:03}" for n in range(1, 73)], problems)
    master = documents[AI_MASTER]
    ai = re.findall(r"^\|\s*([AB]\d{2})\s*\|", master, re.M)
    ai += re.findall(r"^### (C\d{2})\s+[–—-]", master, re.M)
    expected_ai = [f"{letter}{n:02}" for letter, count in (("A", 24), ("B", 12), ("C", 7))
                   for n in range(1, count + 1)]
    coverage(AI_MASTER, ai, expected_ai, problems)
    if not re.search(r"^## 6\. .*INPINITY_META_ARCHITECT", master, re.M) or "M01" not in master:
        problems.append({"source": AI_MASTER, "missing": ["M01"]})
    decisions = re.findall(r"^### (DEC-\d{3})\s+[–—-]", documents[DECISIONS], re.M)
    # Decisions may grow independently; all existing IDs must remain unique and contiguous.
    highest = max((int(d.split("-")[1]) for d in decisions), default=0)
    coverage(DECISIONS, decisions, [f"DEC-{n:03}" for n in range(1, max(31, highest) + 1)], problems)
    rows = original_backlog(documents[MATRIX])
    evidence = Counter(row["evidence"] for row in rows)
    try:
        gates = production_gates(documents[PRODUCTION_MASTER])
    except (ValueError, KeyError) as err:
        gates = []
        problems.append({"source":PRODUCTION_MASTER,"error":str(err)})
    economy = economic_requirements(documents, problems)
    return {"economic_requirement_inventory": economy, "production_gate_inventory":{"fundament":sum(x["id"].startswith("F") for x in gates),
                                        "harmonized":sum(x["id"].startswith("H") for x in gates),
                                        "document_checked":sum(x["document_checked"] for x in gates),
                                        "formal_acceptance_verified":0},"original_matrix_evidence": dict(evidence), "markdown_count": len(documents), "indexed_count": len(set(listed)),
            "chain_catalog_counts": counts, "chain_ids": sum(counts.values()),
            "ai_citizen_ids": len(set(citizen)), "ai_master_ids": len(set(ai)),
            "governance_ids": len(set(governance + solidarity)),
            "decisions": len(set(decisions)), "problems": problems}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--json", action="store_true", help="Include per-document byte hashes and counts")
    parser.add_argument("--backlog", action="store_true",
                        help="Include original ideas 1-391 with partial or missing evidence")
    parser.add_argument("--tasks", action="store_true", help="List Markdown task lines with paths and line numbers")
    args = parser.parse_args()
    try:
        docs, manifest = read_markdown(ROOT, tracked_markdown(ROOT))
        result = audit(docs)
        tasks = list(checklist(docs))
        result["markdown_task_markers"] = dict(Counter(item["status"] for item in tasks))
        if args.tasks:
            result["tasks"] = tasks
        if args.backlog:
            result["backlog"] = [row for row in original_backlog(docs[MATRIX])
                                 if row["evidence"] != "milestone"]
        if args.json:
            result["documents"] = manifest
        print(json.dumps(result, indent=2, ensure_ascii=False))
        return 1 if result["problems"] else 0
    except (OSError, ValueError, KeyError, subprocess.SubprocessError) as exc:
        print(f"Documentation audit failed: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
