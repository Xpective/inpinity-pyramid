"""Local-only recovery of the existing selected Genome V3 artifacts.

Never import archive-provided paths, executable code, or private databases.
Restoration creates a new directory; it cannot activate the live AI.
"""
import json
import shutil
from pathlib import Path

from knowledge import genome_v3 as v3, commitment_registry as registry
from knowledge import continuity as continuity
from pyramid_language import commitment

SCHEMA = "inpinity.knowledge-genome-recovery.v1"
LINK = "inpinity.knowledge-genome-study-link.v1"
MAX_FILE = 8 * 1024 * 1024
MAX_ARCHIVE = 64 * 1024 * 1024


def read_json(path, limit=MAX_FILE):
    with path.open("rb") as stream:
        raw = stream.read(limit+1)
    if not 0 < len(raw) <= limit:
        raise ValueError("artifact size")
    def unique(items):
        result = {}
        for k, v in items:
            if k in result:
                raise ValueError("duplicate key")
            result[k] = v
        return result
    return json.loads(raw, object_pairs_hook=unique)


def check_size(obj):
    if len(continuity.canonical(obj)) > MAX_ARCHIVE:
        raise ValueError("recovery archive size")


def build(pins, data, expected_genome):
    genome = v3.manifest(pins)
    if not continuity.hash_ok(expected_genome) or commitment(genome) != expected_genome:
        raise ValueError("untrusted genome")
    check_size(data)
    if any(len(continuity.canonical(obj)) > MAX_FILE for obj in data.values()):
        raise ValueError("artifact size")
    v3.validate(pins, data)
    bundle = v3.bundle(genome)
    body = {"schema": SCHEMA, "classification": "local-selected-artifacts-only",
            "pins": pins, "artifacts": data, "genome": genome, "proofs": bundle,
            "receipt": registry.receipt(genome), "active_knowledge": False,
            "stored_on_chain": False}
    check_size(body)
    return dict(body, recovery_sha256=continuity.pin(SCHEMA,body))


def capture(home, pins, expected_genome):
    # All paths originate in the existing fixed V3 mapping.
    genome = v3.manifest(pins)
    if commitment(genome) != expected_genome:
        raise ValueError("untrusted genome")
    data = {}
    total = 0
    for key, directory in v3.DIRS.items():
        path = home / directory / (pins[key]+".json")
        if key == "genome.v1" and not path.exists():
            continue
        if path.is_symlink() or not path.resolve().is_relative_to(home.resolve()):
            raise ValueError("artifact path outside home")
        obj = read_json(path)
        total += len(continuity.canonical(obj))
        if total > MAX_ARCHIVE:
            raise ValueError("artifact budget")
        data[key] = obj
    if "genome.v1" not in data:
        data["genome.v1"] = data["genome.v2"]["base"]
    return build(pins,data,expected_genome)


def verify(archive, expected_recovery, expected_genome):
    if not isinstance(archive,dict) or not continuity.hash_ok(expected_recovery):
        raise ValueError("archive or external pin")
    check_size(archive)
    if archive.get("recovery_sha256") != expected_recovery:
        raise ValueError("recovery pin mismatch")
    actual = build(archive["pins"],archive["artifacts"],expected_genome)
    if continuity.canonical(actual) != continuity.canonical(archive):
        raise ValueError("recomputed recovery differs")
    if actual["recovery_sha256"] != expected_recovery:
        raise ValueError("recomputed recovery pin mismatch")
    return actual


def restore(archive, expected_recovery, expected_genome, destination):
    verified = verify(archive,expected_recovery,expected_genome)
    destination = Path(destination)
    # Exclusive directory creation prevents merging into existing/live state.
    # No success marker is emitted until the entire recovered tree replays.
    destination.mkdir(mode=0o700,parents=False,exist_ok=False)
    try:
        def save(folder, digest, obj):
            folder.mkdir(mode=0o700,parents=True,exist_ok=True)
            payload = json.dumps(obj,ensure_ascii=False,sort_keys=True,indent=2,allow_nan=False)+"\n"
            with (folder/(digest+".json")).open("x",encoding="utf-8") as stream:
                stream.write(payload)
        for key,directory in v3.DIRS.items():
            save(destination/directory,verified["pins"][key],verified["artifacts"][key])
        genome,proofs = verified["genome"],verified["proofs"]
        save(destination/"genomes-v3",expected_genome,genome)
        save(destination/"genomes-v3/proofs",commitment(proofs),proofs)
        actual = registry.check_snapshot(destination,verified["pins"])
        if actual != verified["receipt"]:
            raise ValueError("restored snapshot differs")
        with (destination/"RECOVERY_VERIFIED.json").open("xb") as stream:
            stream.write(continuity.canonical({"recovery_sha256":expected_recovery,
                "genome_sha256":expected_genome,"verified_artifacts":len(v3.DIRS),
                "active_knowledge":False}))
    except BaseException:
        shutil.rmtree(destination)
        raise
    return {"genome_sha256":expected_genome,"recovery_sha256":expected_recovery,
            "restored_artifacts":len(v3.DIRS),"verified_proofs":len(proofs["proofs"]),
            "active_knowledge":False,"stored_on_chain":False}


def bind_study(history, study_pin, archive, recovery_pin, genome_pin):
    """A separate link: never rewrite the earlier V1 continuity passport."""
    tip = continuity.verify_history(history,study_pin)
    recovered = verify(archive,recovery_pin,genome_pin)
    body = {"schema":LINK,"study_passport_sha256":study_pin,
            "chain_id":tip["chain_id"],"genesis_root":tip["genesis_root"],
            "window_end":tip["window_end"],"genome_sha256":genome_pin,
            "genome_merkle_root":recovered["genome"]["merkle"]["root"],
            "genome_recovery_sha256":recovery_pin,"active_knowledge":False,
            "chain_anchor_verified":False,"stored_on_chain":False}
    return dict(body,link_sha256=continuity.pin(LINK,body))
