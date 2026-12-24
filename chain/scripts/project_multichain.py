"""Pinned, offline multichain project review; no RPC, settlement or deploy authority."""
import re

from contract_event_reader import digest, require
from project_compatibility import MAX_COMPONENTS, MAX_EDGES, affected_components

SCHEMA = "inpinity.project-compatibility.study.v2"
NETWORK_DOMAIN = "inpinity.project-network.study.v1"
MAX_NETWORKS = 64
BASE58 = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
CAPABILITIES = {
    "cosmos": {"bank-read", "module-read", "event-read", "ibc-route"},
    "evm": {"contract-read", "contract-deploy", "event-read", "transaction-trace", "abi-verify"},
    "solana": {"program-read", "program-deploy", "instruction-read", "event-read", "idl-verify"},
}
DEPLOYABLE = {"cosmos": {"native", "module"}, "evm": {"contract", "token", "nft"},
              "solana": {"program", "token", "nft"}}
OTHER_KINDS = {"runtime", "interface", "app"}


def _hash(value):
    return type(value) is str and re.fullmatch(r"[a-f0-9]{64}", value) is not None and value != "0"*64


def _identifier(value):
    return type(value) is str and re.fullmatch(r"[a-z][a-z0-9_.-]{0,95}", value) is not None


def _version(value):
    return type(value) is str and re.fullmatch(r"[A-Za-z0-9._+-]{1,96}", value) is not None


def _base58_32(value):
    require(type(value) is str and 32 <= len(value) <= 44 and all(c in BASE58 for c in value), "invalid base58 identity")
    n = 0
    for c in value:
        n = n*58 + BASE58.index(c)
    zeros = len(value) - len(value.lstrip("1"))
    raw = b"\x00"*zeros + n.to_bytes((n.bit_length()+7)//8, "big")
    require(len(raw) == 32, "invalid base58 identity length")
    return raw


def network_id(row):
    """Stable network namespace; runtime versions/capabilities are not identity."""
    require(type(row) is dict and set(row) == {"family", "reference", "genesis_hash", "runtime_version", "capability_pin", "capabilities"}, "network fields")
    family, ref, genesis = row["family"], row["reference"], row["genesis_hash"]
    require(type(family) is str and family in CAPABILITIES and _hash(genesis), "network identity")
    if family == "cosmos":
        require(type(ref) is str and re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,127}", ref) is not None, "cosmos chain reference")
    elif family == "evm":
        require(type(ref) is str and re.fullmatch(r"[1-9][0-9]{0,77}", ref) is not None and int(ref).bit_length() <= 256, "evm chain reference")
    else:
        require(_base58_32(ref).hex() == genesis, "solana genesis reference mismatch")
    caps = row["capabilities"]
    require(_version(row["runtime_version"]) and _hash(row["capability_pin"]), "runtime profile pins")
    require(type(caps) is list and len(caps) <= len(CAPABILITIES[family])
            and all(type(c) is str and c in CAPABILITIES[family] for c in caps)
            and caps == sorted(set(caps)), "noncanonical or unsupported capability declarations")
    return digest([NETWORK_DOMAIN, family, ref, genesis])


def _locator(family, kind, value):
    if kind in OTHER_KINDS:
        require(_identifier(value), "invalid logical locator")
    elif family == "cosmos":
        if kind == "native":
            require(type(value) is str and re.fullmatch(r"[A-Za-z][A-Za-z0-9/:._-]{2,127}", value) is not None, "native denomination")
        else:
            require(_identifier(value), "native module locator")
    elif family == "evm":
        require(type(value) is str and re.fullmatch(r"0x[a-f0-9]{40}", value) is not None and value != "0x"+"0"*40, "evm address")
    else:
        _base58_32(value)


def component_id(network, local_id):
    require(_hash(network) and _identifier(local_id), "component namespace")
    return network + "/" + local_id


def _parse(doc, pin):
    require(type(doc) is dict and set(doc) == {"schema", "origin_pin", "origin_network", "networks", "components", "dependencies"}, "manifest fields")
    require(doc["schema"] == SCHEMA and _hash(doc["origin_pin"]) and _hash(doc["origin_network"]), "origin identity")
    nets, rows, links = doc["networks"], doc["components"], doc["dependencies"]
    require(type(nets) is list and 0 < len(nets) <= MAX_NETWORKS and type(rows) is list
            and 0 < len(rows) <= MAX_COMPONENTS and type(links) is list and len(links) <= MAX_EDGES, "manifest bounds")
    networks = {}
    for row in nets:
        key = network_id(row)
        require(key not in networks, "duplicate network")
        networks[key] = row
    require(doc["origin_network"] in networks and networks[doc["origin_network"]]["family"] == "cosmos", "missing native project origin")
    components, deployed = {}, set()
    for row in rows:
        require(type(row) is dict and set(row) == {"id", "network", "kind", "locator", "version", "artifact", "interface"}, "component fields")
        key = component_id(row["network"], row["id"])
        require(row["network"] in networks and key not in components, "duplicate or unknown network component")
        family = networks[row["network"]]["family"]
        kind = row["kind"]
        require(type(kind) is str and kind in DEPLOYABLE[family] | OTHER_KINDS, "component kind/runtime mismatch")
        _locator(family, kind, row["locator"])
        require(_version(row["version"]) and _hash(row["artifact"]) and _hash(row["interface"]), "component pins")
        if kind in DEPLOYABLE[family]:
            # One physical deployment/denom per namespace; token and NFT
            # labels cannot create duplicate representations of an address.
            physical = (row["network"], "module" if kind == "module" else "asset", row["locator"])
            require(physical not in deployed, "duplicate deployment locator")
            deployed.add(physical)
        components[key] = row
    edges = {}
    for edge in links:
        require(type(edge) is dict and set(edge) == {"caller", "target", "kind", "evidence_pin"}, "dependency fields")
        caller, target = edge["caller"], edge["target"]
        require(type(caller) is str and type(target) is str and caller in components and target in components
                and caller != target and (caller,target) not in edges, "dependency identity")
        local = components[caller]["network"] == components[target]["network"]
        if local:
            require(edge["kind"] == "local" and edge["evidence_pin"] == "", "local dependency type")
        else:
            require(edge["kind"] in ("external-observation", "bridge-route") and _hash(edge["evidence_pin"]), "cross-network route required")
        edges[caller,target] = edge
    require(_hash(pin) and digest(doc) == pin, "manifest pin")
    return networks, components, edges


def review_multichain(before, before_pin, after, after_pin):
    """Compare independently pinned declarations using the existing impact traversal.

    No network discovery, code verification, bridge authentication or finality.
    A network or artifact declaration is never a grant of capability.
    """
    old_n, old, old_e = _parse(before, before_pin)
    new_n, new, new_e = _parse(after, after_pin)
    require(before["origin_pin"] == after["origin_pin"] and before["origin_network"] == after["origin_network"], "project origin changed")
    changed_networks = sorted(k for k in old_n.keys() | new_n.keys() if old_n.get(k) != new_n.get(k))
    network_set = set(changed_networks)
    changed = set()
    matrix = []
    for key in sorted(old.keys() | new.keys()):
        a, b = old.get(key), new.get(key)
        if a is None:
            status = "ADDED_REVIEW"
        elif b is None:
            status = "REMOVED_REVIEW"
        elif a["kind"] != b["kind"] or a["locator"] != b["locator"]:
            status = "DEPLOYMENT_CHANGED_REVIEW"
        elif a["interface"] != b["interface"]:
            status = "INTERFACE_CHANGED_REVIEW"
        elif a != b:
            status = "ARTIFACT_OR_VERSION_CHANGED_REVIEW"
        elif a["network"] in network_set:
            status = "RUNTIME_PROFILE_CHANGED_REVIEW"
        else:
            status = "UNCHANGED_DECLARATION"
        if status != "UNCHANGED_DECLARATION":
            changed.add(key)
        row = b if b is not None else a
        matrix.append({"id": key, "network": row["network"], "local_id": row["id"], "status": status})
    changed_edges = sorted(k for k in old_e.keys() | new_e.keys() if old_e.get(k) != new_e.get(k))
    for caller, target in changed_edges:
        changed.update((caller,target))
    affected = affected_components(changed, old_e.keys() | new_e.keys())
    body = {"schema": SCHEMA, "origin_pin": before["origin_pin"], "before_pin": before_pin, "after_pin": after_pin,
            "matrix": matrix, "changed_networks": changed_networks, "changed_dependencies": [list(e) for e in changed_edges],
            "affected": sorted(affected), "network_authenticated": False, "runtime_capabilities_verified": False,
            "execution_verified": False, "external_finality_verified": False, "settlement_authorized": False,
            "upgrade_authorized": False, "compatibility_proven": False}
    return {"body": body, "report_sha256": digest(body)}
