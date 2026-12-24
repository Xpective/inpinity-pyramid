"""Detached multichain event routing and project interaction read model.

No network calls, proof verifier, persistent index, wallet authority or settlement.
Every input must be independently pinned by the host; pins alone are not proof.
"""
import re
from contract_event_reader import digest, require
from project_multichain import _parse, _base58_32
from transaction_evidence import normalize_observation, _hex, _uint

SCHEMA = "inpinity.multichain-event-router.study.v1"
MAX_OBSERVATIONS = 1024
MAX_LINKS_PER_OBSERVATION = 16
MODELS = {
    "cometbft": ("cosmos", ("trusted signed headers and validator transitions", "transaction and result inclusion")),
    "ethereum-pos": ("evm", ("trusted beacon checkpoint and fork-aware finality", "execution ancestry and receipt trie inclusion")),
    "evm-rollup": ("evm", ("chain-specific L1 settlement and challenge/proof rules", "canonical L2 ancestry and receipt inclusion")),
    "solana": ("solana", ("trusted rooted finalized ancestry and network-specific consensus evidence", "transaction and instruction execution evidence")),
}


def review_profiles(networks, profiles, expected_pin):
    require(type(profiles) is dict and len(profiles) <= len(networks), "finality profiles")
    for key, row in profiles.items():
        require(key in networks and type(row) is dict and set(row) ==
                {"model", "checkpoint_height", "checkpoint_hash", "trust_pin"}, "finality profile fields")
        model = row["model"]
        require(type(model) is str and model in MODELS and MODELS[model][0] == networks[key]["family"],
                "finality model mismatch")
        require(_uint(row["checkpoint_height"], 1) and _hex(row["checkpoint_hash"])
                and _hex(row["trust_pin"]), "checkpoint fields")
    require(_hex(expected_pin) and digest(profiles) == expected_pin, "finality profile pin")
    return profiles


def assess_finality(body, profiles):
    """Checkpoint consistency only. Even exact equality is not finality."""
    p = profiles.get(body["profile"]["network"])
    required = []
    if p is None:
        status = "UNCONFIGURED"
        required.append("independently authenticated network trust profile")
    else:
        required.extend(MODELS[p["model"]][1])
        if body["height"] > p["checkpoint_height"]:
            status = "AFTER_DECLARED_CHECKPOINT"
        elif body["height"] == p["checkpoint_height"]:
            status = ("DECLARED_CHECKPOINT_MATCH" if body["block_hash"] == p["checkpoint_hash"]
                      else "DECLARED_CHECKPOINT_CONFLICT")
        else:
            status = "ANCESTRY_REQUIRED"
    if body["profile"]["kind"] == "packet":
        required.append("authenticated source commitment, counterparty client and packet lifecycle")
    return {"status": status, "model": None if p is None else p["model"],
            "required": required, "proof_verified": False, "finality_verified": False,
            "settlement_authorized": False}


def _account(family, account):
    if family == "cosmos":
        require(_hex(account, 20), "native account encoding")
    elif family == "evm":
        require(type(account) is str and re.fullmatch(r"0x[a-f0-9]{40}", account) is not None
                and account != "0x"+"0"*40, "EVM account encoding")
    else:
        _base58_32(account)
    return account


def route(manifest, manifest_pin, batch, batch_pin, profiles, profiles_pin):
    """Recompute every reference using the existing adapter implementation.

    Multiple report variants per stable position are preserved, not replaced.
    Component/account edges are declarations supplied with the observations,
    never decoded call traces, proved ownership or actual contract interaction.
    """
    networks, components, dependencies = _parse(manifest, manifest_pin)
    review_profiles(networks, profiles, profiles_pin)
    require(type(batch) is list and len(batch) <= MAX_OBSERVATIONS, "event batch bound")
    groups, accounts, links = {}, {}, set()
    for row in batch:
        require(type(row) is dict and set(row) == {"network","adapter","observation","observation_pin","components","accounts"},
                "event route fields")
        key = row["network"]
        require(type(key) is str and key in networks, "unknown event network")
        ids, actors = row["components"], row["accounts"]
        require(type(ids) is list and len(ids) <= MAX_LINKS_PER_OBSERVATION and all(type(x) is str for x in ids)
                and len(set(ids)) == len(ids), "component association bound")
        require(type(actors) is list and len(actors) <= MAX_LINKS_PER_OBSERVATION, "account association bound")
        report = normalize_observation(networks[key],row["adapter"],row["observation"],row["observation_pin"])
        body = report["body"]
        eid, revision = body["evidence_id"], report["report_sha256"]
        group = groups.setdefault(eid, {})
        group[revision] = {"evidence":report,"finality":assess_finality(body,profiles)}
        event = "event:"+eid
        for cid in ids:
            require(cid in components and components[cid]["network"] == key, "foreign component association")
            links.add(("component:"+cid,event,"declared-event-association",revision))
        seen = set()
        for actor in actors:
            require(type(actor) is dict and set(actor) == {"account","role"}
                    and actor["role"] in ("signer","participant","recipient"), "account association")
            value = _account(networks[key]["family"],actor["account"])
            pair = (value,actor["role"])
            require(pair not in seen, "duplicate account association")
            seen.add(pair)
            aid = "account:"+digest([SCHEMA,key,value])
            accounts[aid] = {"id":aid,"network":key,"account":value,"ownership_verified":False}
            links.add((aid,event,"declared-"+actor["role"],revision))
    require(_hex(batch_pin) and digest(batch) == batch_pin, "event batch pin")
    events = []
    for eid, variants in sorted(groups.items()):
        # Repeated identical evidence is idempotent. Divergence is not proof
        # of a fork: providers, relay placement or payload interpretation may differ.
        events.append({"id":"event:"+eid,"evidence_id":eid,"variants":[variants[v] for v in sorted(variants)],
                       "divergent_observations":len(variants)>1})
    for (caller,target), edge in dependencies.items():
        links.add(("component:"+caller,"component:"+target,"declared-"+edge["kind"],edge["evidence_pin"]))
    graph = {"components":[{"id":"component:"+k,"network":v["network"],"kind":v["kind"],"locator":v["locator"]}
                           for k,v in sorted(components.items())],
             "accounts":[accounts[k] for k in sorted(accounts)],
             "edges":[{"from":a,"to":b,"kind":c,"reference":d} for a,b,c,d in sorted(links)]}
    body = {"schema":SCHEMA,"origin_pin":manifest["origin_pin"],"manifest_pin":manifest_pin,"batch_pin":batch_pin,
            "profiles_pin":profiles_pin,"observations":len(batch),"unique_events":len(events),
            "divergent_events":sum(e["divergent_observations"] for e in events),"events":events,"graph":graph,
            "network_authenticated":False,"interactions_verified":False,"finality_verified":False,
            "settlement_authorized":False,"deployment_authorized":False}
    return {"body":body,"report_sha256":digest(body)}
