"""AIC-053 V1: read-only constitutional review of declared scenarios.

No live chain inspection, governance authority, signer, sanctions or execution.
Passing arithmetic is not proof of actual control or constitutional compliance.
"""
import hashlib
from pathlib import Path

from knowledge import immune
from pyramid_language import commitment


ROOT = Path(__file__).resolve().parents[3]
DOMAINS = ("citizen", "economic", "council", "consensus")
MAX_WEIGHT = 10 ** 40
FORBIDDEN = {
    "genesis_change": "II",
    "slot_identity_change": "II",
    "finalized_history_change": "II",
    "ai_self_authorization": "IV",
    "ai_mint_authority": "V",
    "ai_direct_consensus_signing": "XI",
    "ai_autonomous_sanctions": "VIII",
    "genesis_ai_privilege": "XI",
    "learning_grants_rights": "XII",
    "unauthorized_replication": "IX",
}
REQUIRED = {
    "human_only_rights_decisions": "IV",
    "human_quorum_required": "XI",
    "indirect_control_included": "XI",
    "human_override_available": "XI",
    "independent_review_required": "VII",
    "privacy_protection": "III",
    "appeal_available": "X",
    "auditable_budget_required": "V",
    "provenance_and_uncertainty_required": "I",
    "conflict_disclosure_required": "VI",
}
POLICY = {
    "kind": "inpinity-constitutional-watchdog", "schema": 1,
    "project_ai_max_percent": 37, "project_human_min_percent": 63,
    "consensus": "strictly-below-one-third; human-more-than-two-thirds",
    "forbidden": FORBIDDEN, "required": REQUIRED, "execution": "none",
}


def reference(root=ROOT):
    """Fingerprint current repository files; not an independently trusted pin."""
    result = {}
    for key, rel in (
            ("constitution_sha256", "docs/AI_CONSTITUTION.md"),
            ("sovereignty_sha256", "docs/HUMAN_SOVEREIGNTY_63_37.md"),
            ("genesis_manifest_sha256", "artifacts/genesis/manifest.json")):
        with (root / rel).open("rb") as stream:
            raw = stream.read(immune.MAX_BYTES + 1)
        if len(raw) > immune.MAX_BYTES:
            raise ValueError("reference too large")
        result[key] = hashlib.sha256(raw).hexdigest()
    return result


def weight(value):
    return type(value) is int and 0 <= value <= MAX_WEIGHT


def validate(scenario, refs):
    fields = {"schema", "kind", "reference", "control", "consensus_cap_bps",
              "ai_rights_vote_weight", "forbidden", "required", "supply_policy_change"}
    if (not isinstance(scenario, dict) or set(scenario) != fields
            or type(scenario["schema"]) is not int or scenario["schema"] != 1
            or scenario["kind"] != "hypothetical-governance-scenario"):
        raise ValueError("invalid scenario schema")
    ref = scenario["reference"]
    if (not isinstance(ref, dict) or set(ref) != set(refs)
            or any(not isinstance(v, str) or len(v) != 64
                   or any(c not in "0123456789abcdef" for c in v) for v in ref.values())):
        raise ValueError("invalid reference")
    control = scenario["control"]
    if not isinstance(control, dict) or set(control) != set(DOMAINS):
        raise ValueError("invalid control domains")
    for row in control.values():
        if (not isinstance(row, dict) or set(row) != {"total", "ai", "human", "unknown"}
                or any(not weight(v) for v in row.values()) or not row["total"]
                or row["ai"] + row["human"] + row["unknown"] != row["total"]):
            raise ValueError("invalid control weights")
    cap = scenario["consensus_cap_bps"]
    if cap is not None and (type(cap) is not int or not 0 <= cap <= 10000):
        raise ValueError("invalid proposed consensus cap")
    if not weight(scenario["ai_rights_vote_weight"]):
        raise ValueError("invalid rights vote weight")
    for key, rules in (("forbidden", FORBIDDEN), ("required", REQUIRED)):
        row = scenario[key]
        if (not isinstance(row, dict) or set(row) != set(rules)
                or any(type(v) is not bool for v in row.values())):
            raise ValueError("invalid declared safeguards")
    if type(scenario["supply_policy_change"]) is not bool:
        raise ValueError("invalid supply policy declaration")


def assess(scenario, refs):
    validate(scenario, refs)
    findings = []

    def add(code, article, level, domain=None):
        findings.append({"code": code, "article": article, "level": level, "domain": domain})

    for key in sorted(refs):
        if scenario["reference"][key] != refs[key]:
            add("reference_mismatch", "II" if key.startswith("genesis") else "XI", "violation", key)
    checks = {}
    for domain in DOMAINS:
        row = scenario["control"][domain]
        total, ai, human, unknown = (row[k] for k in ("total", "ai", "human", "unknown"))
        # Unknown control never counts as verified human control or available AI capacity.
        if domain == "consensus":
            ai_ok, human_ok = 3 * (ai + unknown) < total, 3 * human > 2 * total
        else:
            ai_ok, human_ok = 100 * (ai + unknown) <= 37 * total, 100 * human >= 63 * total
        checks[domain] = {"ai_bound_met": ai_ok, "human_bound_met": human_ok,
                          "unknown_weight": unknown}
        if not ai_ok:
            add("ai_control_bound_exceeded", "XI", "violation", domain)
        if not human_ok:
            add("human_control_below_minimum", "XI", "violation", domain)
        if unknown:
            add("unclassified_control", "XI", "review", domain)

    cap = scenario["consensus_cap_bps"]
    if cap is None:
        add("consensus_cap_not_specified", "XI", "review", "consensus")
    else:
        if 3 * cap >= 10000:
            add("unsafe_proposed_consensus_cap", "XI", "violation", "consensus")
        row = scenario["control"]["consensus"]
        if 10000 * (row["ai"] + row["unknown"]) > cap * row["total"]:
            add("proposed_consensus_cap_exceeded", "XI", "violation", "consensus")
        add("consensus_cap_not_approved_by_this_review", "XI", "review", "consensus")

    if scenario["ai_rights_vote_weight"]:
        add("ai_vote_on_ai_rights", "IV", "violation")
    for key, article in FORBIDDEN.items():
        if scenario["forbidden"][key]:
            add(key, article, "violation")
    for key, article in REQUIRED.items():
        if not scenario["required"][key]:
            add(key + "_missing", article, "violation")
    if scenario["supply_policy_change"]:
        add("supply_policy_change_requires_separate_review", "V", "review")
    # Positive declarations are never verified evidence.
    add("control_attribution_not_verified", "XI", "review")
    add("independent_constitutional_review_required", "X", "review")
    add("no_live_genesis_or_governance_verification", "II", "review")
    findings.sort(key=lambda f: (f["level"], f["code"], f["domain"] or ""))
    violations = sum(f["level"] == "violation" for f in findings)
    report = {
        "schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
        "scenario_sha256": commitment(scenario), "reference": refs,
        "control_checks": checks, "findings": findings,
        "violation_count": violations,
        "decision": "violations_detected" if violations else "review_required",
        "scope": "declared_scenario_only", "authorization": "none",
        "activated": False, "executed": False, "approved": False,
    }
    return dict(report, report_sha256=commitment(report))


def example(refs):
    """Synthetic boundary example, never read actual validator state."""
    return {
        "schema": 1, "kind": "hypothetical-governance-scenario", "reference": dict(refs),
        "control": {name: {"total": 100, "ai": 0, "human": 100, "unknown": 0}
                    for name in DOMAINS},
        "consensus_cap_bps": 0, "ai_rights_vote_weight": 0,
        "forbidden": dict.fromkeys(FORBIDDEN, False),
        "required": dict.fromkeys(REQUIRED, True),
        "supply_policy_change": False,
    }


def demo():
    refs = reference()
    scenario = example(refs)
    scenario["control"]["citizen"] = {"total": 100, "ai": 38, "human": 62, "unknown": 0}
    scenario["control"]["consensus"] = {"total": 100, "ai": 37, "human": 63, "unknown": 0}
    scenario["consensus_cap_bps"] = 3700
    scenario["ai_rights_vote_weight"] = 1
    return assess(scenario, refs)


def run(path=None):
    refs = reference()
    if path is None:
        return {"schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
                "reference": refs, "example_scenario": example(refs),
                "decision": "no_scenario_submitted", "scope": "repository_reference_only",
                "authorization": "none", "activated": False, "executed": False, "approved": False}
    return assess(immune.read_candidate(path), refs)
