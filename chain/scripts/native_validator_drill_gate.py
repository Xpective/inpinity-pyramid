"""Strict four-peer drill observation gate; not a cryptographic verifier."""

def checkpoint_gate(obs, snapshots, ids, plan_pin, private, addresses, min_height):
    if obs.get("checkpoint_agreement") != "four_peer_reported_match":
        return "monitor agreement"
    rows = obs.get("nodes", [])
    if len(rows) != 4 or len(snapshots) != 4 or len(ids) != 4:
        return "four snapshots required"
    enrolled = {i["Slot"]: i["NodeID"] for i in ids}
    if set(enrolled) != {1, 2, 3, 4} or len(set(enrolled.values())) != 4:
        return "roster identity"
    seen = set()
    points = []
    fields = ("Height", "AppHash", "BlockHash", "FollowingBlockHash", "ArchivePin")
    monitor_fields = ("height", "app_hash", "block_hash", "following_block_hash", "archive_pin")
    for row, snap in zip(rows, snapshots):
        slot = row.get("slot")
        if slot not in enrolled or slot in seen or snap.get("Slot") != slot or snap.get("NodeID") != enrolled[slot] or row.get("node_id") != enrolled[slot]:
            return "snapshot identity"
        seen.add(slot)
        if row.get("status") != "observed" or snap.get("Running") is not True or snap.get("CatchingUp") is not False:
            return "snapshot not active"
        if snap.get("PeerPolicySHA256") != plan_pin or snap.get("PrivateTopology") is not private:
            return "peer policy"
        expected = {node: addresses[s] for s, node in enrolled.items() if s != slot}
        peers = snap.get("AuthenticatedPeers")
        if not isinstance(peers, list) or len(peers) != 3:
            return "missing authenticated peer"
        actual = {p.get("NodeID"): p.get("RemoteIP") for p in peers if p.get("IdentityAndAddressMatch") is True}
        if actual != expected:
            return "authenticated peer mismatch"
        point, reported = snap.get("Point"), row.get("checkpoint")
        if not isinstance(point, dict) or not isinstance(reported, dict) or snap.get("Proof") is None:
            return "checkpoint or proof unavailable"
        value = tuple(point.get(k) for k in fields)
        if type(value[0]) is not int or value[0] < min_height:
            return "minimum checkpoint height"
        if value != tuple(reported.get(k) for k in monitor_fields):
            return "monitor snapshot advanced"
        points.append(value)
    if len(set(points)) != 1:
        return "checkpoint divergence"
    return None
