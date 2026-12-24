"""Offline visual workflow compiler and synthetic interaction rehearsal.

No VM, ABI decoding, RPC, transaction signing, funds or execution authority.
Scenario outcomes are explicitly supplied fixtures, not contract predictions.
"""
import heapq
from contract_event_reader import digest, require
from project_multichain import _parse, _identifier
from transaction_evidence import _hex
from multichain_event_router import route

SCHEMA = "inpinity.contract-composer.study.v1"
MAX_STEPS = 256
MAX_PARENTS = 16
OPERATIONS = {
    "cosmos": {"native": ("bank-read",), "module": ("module-read",)},
    "evm": {k: ("contract-read",) for k in ("contract", "token", "nft")},
    "solana": {k: ("program-read",) for k in ("program", "token", "nft")},
}


def _compile(manifest, manifest_pin, plan, plan_pin):
    networks, components, declared = _parse(manifest, manifest_pin)
    require(type(plan) is dict and set(plan) == {"schema", "origin_pin", "manifest_pin", "steps"}
            and plan["schema"] == SCHEMA and plan["origin_pin"] == manifest["origin_pin"]
            and plan["manifest_pin"] == manifest_pin, "workflow identity")
    rows = plan["steps"]
    require(type(rows) is list and 0 < len(rows) <= MAX_STEPS, "workflow size")
    steps, followers, indegree, crossings = {}, {}, {}, set()
    for step in rows:
        require(type(step) is dict and set(step) == {"id", "component", "mode", "interface_pin", "input_pin", "parents"}, "workflow step fields")
        key, cid = step["id"], step["component"]
        require(_identifier(key) and key not in steps and type(cid) is str and cid in components, "workflow step identity")
        component = components[cid]
        network = networks[component["network"]]
        needed = OPERATIONS[network["family"]].get(component["kind"])
        require(needed is not None and all(c in network["capabilities"] for c in needed), "missing declared read capability")
        require(step["mode"] in ("read", "hypothetical-call") and step["interface_pin"] == component["interface"]
                and _hex(step["input_pin"]), "workflow operation or interface pin")
        parents = step["parents"]
        require(type(parents) is list and len(parents) <= MAX_PARENTS and all(_identifier(p) for p in parents)
                and len(set(parents)) == len(parents) and key not in parents, "workflow parents")
        steps[key] = step
        indegree[key] = len(parents)
    for key, step in steps.items():
        cid = step["component"]
        for p in step["parents"]:
            require(p in steps, "missing parent step")
            upstream = steps[p]["component"]
            require(cid == upstream or (cid, upstream) in declared, "undeclared component dependency")
            if components[cid]["network"] != components[upstream]["network"]:
                require(declared[cid,upstream]["kind"] in ("external-observation","bridge-route"), "missing cross-network route")
                crossings.add((p,key))
            followers.setdefault(p, []).append(key)
    require(_hex(plan_pin) and digest(plan) == plan_pin, "workflow pin")
    ready = [key for key, n in indegree.items() if n == 0]
    heapq.heapify(ready)
    order = []
    while ready:
        key = heapq.heappop(ready)
        order.append(key)
        for child in followers.get(key, ()):
            indegree[child] -= 1
            if indegree[child] == 0:
                heapq.heappush(ready, child)
    require(len(order) == len(steps), "cyclic workflow requires explicit bounded iteration design")
    return steps, components, order, crossings


def _scenario(scenario, scenario_pin, plan_pin, steps):
    require(type(scenario) is dict and set(scenario) == {"plan_pin", "outcomes"} and scenario["plan_pin"] == plan_pin, "scenario identity")
    rows = scenario["outcomes"]
    require(type(rows) is list and len(rows) == len(steps), "scenario coverage")
    result = {}
    for row in rows:
        require(type(row) is dict and set(row) == {"step", "status", "output_pin"}, "scenario fields")
        key, status = row["step"], row["status"]
        require(type(key) is str and key in steps and key not in result and status in ("ok","revert","unavailable"), "scenario result")
        require(_hex(row["output_pin"]) if status == "ok" else row["output_pin"] == "", "scenario output")
        result[key] = row
    require(_hex(scenario_pin) and digest(scenario) == scenario_pin, "scenario pin")
    return result


def review_workflow(manifest, manifest_pin, plan, plan_pin, scenario, scenario_pin,
                    batch, batch_pin, profiles, profiles_pin):
    steps, components, order, crossings = _compile(manifest, manifest_pin, plan, plan_pin)
    outcomes = _scenario(scenario, scenario_pin, plan_pin, steps)
    routed = route(manifest, manifest_pin, batch, batch_pin, profiles, profiles_pin)
    # This is a conservative orchestration rehearsal, not atomic rollback
    # or execution. Crossing a network always requires a separate protocol.
    results = {}
    for key in order:
        step = steps[key]
        blockers = sorted(p for p in step["parents"] if results[p]["status"] != "FIXTURE_OK")
        boundary = sorted(p for p in step["parents"] if (p,key) in crossings)
        if boundary:
            status = "CROSS_NETWORK_BARRIER"
        elif blockers:
            status = "BLOCKED_BY_PARENT"
        else:
            status = {"ok":"FIXTURE_OK","revert":"FIXTURE_REVERT","unavailable":"FIXTURE_UNAVAILABLE"}[outcomes[key]["status"]]
        results[key] = {"id":key,"status":status,"blocked_parents":blockers,"cross_network_parents":boundary,
                        "output_pin":outcomes[key]["output_pin"] if status == "FIXTURE_OK" else ""}
    risks = [{"code":"NO_EXECUTION_PROOF","scope":"workflow"},
             {"code":"NO_FINALITY_PROOF","scope":"workflow"}]
    for a,b in sorted(crossings):
        risks.append({"code":"NON_ATOMIC_NETWORK_BOUNDARY","scope":b,"parent":a})
    for key in order:
        status = results[key]["status"]
        if status != "FIXTURE_OK":
            risks.append({"code":status,"scope":key})
    for event in routed["body"]["events"]:
        if event["divergent_observations"]:
            risks.append({"code":"DIVERGENT_OBSERVATIONS","scope":event["id"]})
        statuses = sorted({v["finality"]["status"] for v in event["variants"]})
        for status in statuses:
            if status != "DECLARED_CHECKPOINT_MATCH":
                risks.append({"code":status,"scope":event["id"]})
    graph = {"nodes":[{"id":key,"component":steps[key]["component"],"network":components[steps[key]["component"]]["network"],
                      "mode":steps[key]["mode"]} for key in order],
             "edges":[{"from":p,"to":key,"kind":"network-barrier" if (p,key) in crossings else "dependency"}
                      for key in order for p in sorted(steps[key]["parents"])]}
    body = {"schema":SCHEMA,"origin_pin":manifest["origin_pin"],"plan_pin":plan_pin,"scenario_pin":scenario_pin,
            "event_report_pin":routed["report_sha256"],"execution_order":order,"results":[results[key] for key in order],
            "graph":graph,"risks":risks,"scenario_complete":all(results[key]["status"]=="FIXTURE_OK" for key in order),
            "vm_executed":False,"state_rollback_verified":False,"atomicity_verified":False,"finality_verified":False,
            "risk_free":False,"transaction_signing_authorized":False,"deployment_authorized":False,"settlement_authorized":False}
    return {"body":body,"report_sha256":digest(body)}
