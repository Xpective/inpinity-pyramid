"""E10/E11/S10. Off-chain snapshot of selected, content-addressed artifacts."""
import re

from curriculum import gap_review
from knowledge import proofs
from knowledge.alignment_numbers import read_artifact
from knowledge.merkle import Accumulator
from pyramid_language import commitment

LANGS = ("de", "grc", "he")
GROUPS = ("love", "word", "peace", "wisdom", "truth", "light", "life")
DIRS = {"genome.v1": "genomes", "genome.v2": "genomes-v2",
        "alignment.batch": "sense-alignments", "numeric.rows": "alignment-numbers",
        "numeric.paths": "alignment-paths", "audit": "evidence-audits",
        "variants": "variant-reviews", "context": "context-reviews",
        "plan": "gap-reviews", "graph": "historical-revisions"}
DIRS.update({"alignment."+k: "sense-alignments" for k in GROUPS})
for language in LANGS:
    DIRS["dna."+language] = "word-dna"
    for version in (1, 2):
        DIRS[f"bridge{version}.{language}"] = "gloss-bridges"


def merkle(records):
    tree = Accumulator()
    for item in records:
        tree.append(item)
    return {"count": tree.count, "root": tree.root()}


def manifest(pins):
    if (set(pins) != set(DIRS) or any(not isinstance(d, str) or not re.fullmatch("[0-9a-f]{64}", d)
                                      for d in pins.values()) or len(set(pins.values())) != len(pins)):
        raise ValueError("invalid V3 snapshot")
    records = [["inpinity-genome-v3", k, pins[k]] for k in sorted(pins)]
    return {"schema": 3, "kind": "offchain-knowledge-genome", "base_genome_sha256": pins["genome.v2"],
            "algorithm": "sha256-ordered-v1", "records": records, "merkle": merkle(records),
            "status": "selected artifact commitments only; no consensus or truth promotion"}


def validate(pins, data):
    if set(data) != set(DIRS) or any(commitment(data[k]) != pins[k] for k in DIRS):
        raise ValueError("snapshot content mismatch")
    v1, v2 = data["genome.v1"], data["genome.v2"]
    for i, genome in enumerate((v1, v2), 1):
        if genome["schema"] != i or genome["kind"] != "offchain-knowledge-genome":
            raise ValueError("wrong genome schema")
    previous = [["graph", g] for g in v2["graphs"]] + [["learning", r] for r in v2["learning"]]
    if (v2["base_genome_sha256"] != pins["genome.v1"] or v2["base"] != v1
            or merkle(previous) != v2["learning_merkle"]):
        raise ValueError("invalid V2 lineage or learning root")
    for lang in LANGS:
        dna = data["dna."+lang]
        if (dna["kind"] != "word-dna" or dna["language"] != lang
                or dna["layer_sha256"] != {k: commitment(v) for k, v in dna["layers"].items()}):
            raise ValueError("invalid DNA layers")
        for version in (1, 2):
            bridge = data[f"bridge{version}.{lang}"]
            if (bridge["schema"] != version or bridge["dna_sha256"] != pins["dna."+lang]
                    or bridge["language"] != lang or bridge["word"] != dna["word"]):
                raise ValueError("bridge mismatch")
    if (data["alignment.batch"]["reports"] != [pins["alignment."+g] for g in GROUPS]
            or any(data["alignment."+g]["group"]["en"] != g for g in GROUPS)):
        raise ValueError("alignment order mismatch")
    for child, field, parent in (
            ("numeric.rows", "batch", "alignment.batch"), ("numeric.paths", "batch", "alignment.batch"),
            ("numeric.paths", "parent", "numeric.rows"), ("audit", "batch", "alignment.batch"),
            ("variants", "audit", "audit"), ("context", "audit", "audit"),
            ("context", "parent", "variants"), ("plan", "parent", "context"),
            ("graph", "context", "context"), ("graph", "plan", "plan")):
        if data[child][field] != pins[parent]:
            raise ValueError(f"{child}: broken {field} link")
    if gap_review.build(data["context"]) != data["plan"]:
        raise ValueError("review plan replay mismatch")
    graph = data["graph"]
    nodes = graph["nodes"]
    if (any(commitment(n) != key for key, n in nodes.items())
            or any(a not in nodes or b not in nodes for a, _, b in graph["edges"])):
        raise ValueError("invalid evidence graph")


def assemble(home, pins):
    result = manifest(pins)
    data = {}
    for key, directory in DIRS.items():
        if key == "genome.v1" and not (home / directory / (pins[key]+".json")).exists():
            continue
        data[key] = read_artifact(home / directory, pins[key])
    data.setdefault("genome.v1", data["genome.v2"]["base"])
    validate(pins, data)
    return result


def verify(proof, trusted, key):
    """The trusted manifest must originate separately from the supplied proof."""
    try:
        index = sorted(DIRS).index(key)
        return (proof["count"] == trusted["merkle"]["count"] == len(DIRS)
                and proof["index"] == index and proof["record"] == trusted["records"][index]
                and proofs.verify(proof, trusted["merkle"]["root"]))
    except (ValueError, KeyError, TypeError, IndexError):
        return False


def bundle(genome):
    items = {}
    for i, row in enumerate(genome["records"]):
        proof = proofs.prove(genome["records"], i)
        if not verify(proof, genome, row[1]):
            raise ValueError("invalid generated proof")
        items[row[1]] = proof
    return {"schema": 1, "kind": "genome-v3-proofs", "genome": commitment(genome), "proofs": items}
