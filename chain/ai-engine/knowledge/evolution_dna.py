"""AIC-043 V1: read-only local checkpoint lineage, not model activation."""
import re

from knowledge import dream, genome_v3, immune, learning_core, links
from knowledge_genome_v3 import SNAPSHOT
from pyramid_language import commitment


POLICY = {"kind": "inpinity-evolution-dna", "schema": 1,
          "lineage": "single-pinned-parent-append-only-v1",
          "genome": "repository-v3-manifest-reference",
          "promotion": "none"}


def genome_reference(pins):
    manifest = genome_v3.manifest(pins)
    return {
        "v1_sha256": pins["genome.v1"], "v2_sha256": pins["genome.v2"],
        "v3_sha256": commitment(manifest), "v3_merkle": manifest["merkle"],
        "status": "manifest_reference_only_local_artifacts_not_reverified",
    }


def checkpoint(core, graph):
    return {
        "lesson": {"version": len(core.events), "head": core.head, "root": core.tree.root()},
        "link": {"version": len(graph.events), "head": graph.head, "root": graph.tree.root()},
    }


def is_digest(value):
    return isinstance(value, str) and re.fullmatch("[0-9a-f]{64}", value) is not None


def parent_checkpoint(parent, expected_parent, reference, core, graph):
    """Check one externally pinned parent and replay both of its ledger prefixes.

    This does not establish a trusted identity, verify the parent's own
    ancestors, or authenticate any historical evaluation or approval.
    """
    if not is_digest(expected_parent) or not isinstance(parent, dict):
        raise ValueError("parent requires a separately pinned SHA-256")
    body = {k: v for k, v in parent.items() if k != "report_sha256"}
    if parent.get("report_sha256") != expected_parent or commitment(body) != expected_parent:
        raise ValueError("parent digest mismatch")
    generation = parent.get("generation")
    ancestor = parent.get("parent_sha256")
    if (type(parent.get("schema")) is not int or parent["schema"] != 1
            or parent.get("kind") != POLICY["kind"]
            or parent.get("policy_sha256") != commitment(POLICY)
            or parent.get("genome_reference") != reference
            or type(generation) is not int or not 1 <= generation <= 2 * learning_core.LIMIT + 1
            or "parent_sha256" not in parent
            or (ancestor is not None if generation == 1 else not is_digest(ancestor))
            or any(parent.get(k) is not False for k in ("activated", "promoted", "executed"))):
        raise ValueError("incompatible parent record")
    prior = parent.get("checkpoint")
    if not isinstance(prior, dict) or set(prior) != {"lesson", "link"}:
        raise ValueError("invalid parent checkpoint")
    for name, length in (("lesson", len(core.events)), ("link", len(graph.events))):
        row = prior[name]
        if (not isinstance(row, dict) or set(row) != {"version", "head", "root"}
                or type(row["version"]) is not int or not 0 <= row["version"] <= length
                or not is_digest(row["head"]) or not is_digest(row["root"])):
            raise ValueError("invalid or truncated parent ledger")
    earlier_core, earlier_graph = learning_core.Core(), links.Graph()
    for item in list(core.events.values())[:prior["lesson"]["version"]]:
        earlier_core.apply(item)
    for item in graph.events[:prior["link"]["version"]]:
        earlier_graph.append(item)
    if checkpoint(earlier_core, earlier_graph) != prior:
        raise ValueError("parent ledger prefix mismatch")
    if generation > prior["lesson"]["version"] + prior["link"]["version"] + 1:
        raise ValueError("parent generation exceeds possible append-only steps")
    return prior


def build(core, graph, pins, parent=None, expected_parent=None):
    if (parent is None) != (expected_parent is None):
        raise ValueError("parent and independent digest pin must be provided together")
    reference = genome_reference(pins)
    current = checkpoint(core, graph)
    generation = 1
    delta = None
    if parent is not None:
        prior = parent_checkpoint(parent, expected_parent, reference, core, graph)
        delta = {name: current[name]["version"] - prior[name]["version"]
                 for name in ("lesson", "link")}
        if not any(delta.values()):
            raise ValueError("no new ledger events; no new generation")
        generation = parent["generation"] + 1
    reflection = dream.build(core, graph)
    report = {
        "schema": 1, "kind": POLICY["kind"], "policy_sha256": commitment(POLICY),
        "generation": generation, "parent_sha256": expected_parent,
        "genome_reference": reference, "checkpoint": current,
        "added_events_since_parent": delta,
        "reflection_sha256": reflection["report_sha256"],
        "memory_sha256": reflection["memory_sha256"],
        "curiosity_sha256": reflection["curiosity_sha256"],
        "knowledge_counts": reflection["memory_counts"],
        "review_candidate_count": reflection["review"]["candidate_count"],
        "decision": "initial_checkpoint" if parent is None else "append_only_candidate",
        "competence_attestation": "not_performed",
        "authorization": "none",
        "activated": False, "promoted": False, "executed": False,
        "privacy": "local_only; commitments_are_not_anonymization",
    }
    return dict(report, report_sha256=commitment(report))


def repository_pins():
    return immune.read_candidate(SNAPSHOT)


def run(path, parent_file=None, expected_parent=None, expected=None, expected_links=None):
    if (parent_file is None) != (expected_parent is None):
        raise ValueError("parent file and independent digest pin must be provided together")
    parent = immune.read_candidate(parent_file) if parent_file is not None else None
    if parent_file is not None and not isinstance(parent, dict):
        raise ValueError("invalid parent file")
    core = learning_core.transact(path, expected=expected)[0]
    graph = links.load(path.with_name("links.sqlite"), expected=expected_links)
    return build(core, graph, repository_pins(), parent, expected_parent)


def demo():
    core, graph = learning_core.Core(), links.Graph()
    pins = repository_pins()
    first = build(core, graph, pins)
    core.apply(dict(id="fixture-a", task="sense", language="de", word="Bank",
                    sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture"))
    graph.append(links.edge(language="de", subject="Bank", predicate="meaning",
                            target_language="de", value="Sitzplatz", source="fixture",
                            locator="example"))
    return build(core, graph, pins, first, first["report_sha256"])
