"""PoLT synthetic reward state machine. No wallet, signer, DB or real AI access."""
from copy import deepcopy
from hashlib import sha256
import json

INITIAL = 100
REWARD = 1
DAILY_LIMIT = 10
DAY = 86400
POLICY = "synthetic-polt-v1"
OPERATOR = "fixture-operator"
REVIEWER = "fixture-reviewer"
HUMAN = "fixture-human"
MAX_EVENTS = 1000


def digest(value):
    return sha256(json.dumps(value, sort_keys=True, ensure_ascii=False,
                             separators=(",", ":")).encode()).hexdigest()


def require(condition, message):
    if not condition:
        raise ValueError(message)


def bounded(value, limit=500):
    return isinstance(value, str) and 0 < len(value.strip()) <= limit


def question_id(question, rubric, expires):
    return digest([POLICY, question, rubric, expires, REWARD])


class Vault:
    """Append-only in-memory fixture events, replayed with the same checks."""
    def __init__(self, events=()):
        self._events = []
        self._state = {"available": INITIAL, "reserved": 0, "paid": 0,
                       "tasks": {}, "days": {}, "receipts": [], "used": set(),
                       "last_at": -1}
        for event in events:
            self.apply(event)

    @property
    def events(self):
        return deepcopy(self._events)

    def report(self):
        s = self._state
        return {"mode": "SIMULATED INPI", "policy": POLICY,
                "initial": INITIAL, "available": s["available"],
                "reserved": s["reserved"], "paid": s["paid"],
                "daily_limit": DAILY_LIMIT, "reward": REWARD,
                "tasks": deepcopy(s["tasks"]), "receipts": deepcopy(s["receipts"]),
                "event_count": len(self._events), "event_head": digest(self._events),
                "real_payment": False, "learning_mutated": False}

    def apply(self, event):
        require(isinstance(event, dict), "invalid event")
        require(len(self._events) < MAX_EVENTS, "event limit")
        e = deepcopy(event)
        fields = {"open": {"question", "rubric", "expires"},
                  "submit": {"answer"}, "review": {"decision", "note"},
                  "settle": set(), "cancel": set(), "expire": set()}
        op = e.get("op")
        require(isinstance(op, str) and op in fields, "unknown operation")
        require(set(e) == {"op", "actor", "at", "id"} | fields[op], "invalid fields")
        at = e["at"]
        require(type(at) is int and 0 <= at <= 2**53-1
                and at >= self._state["last_at"], "invalid event time")
        s = deepcopy(self._state)
        uid = e["id"]
        require(isinstance(uid, str) and len(uid) == 64, "invalid task ID")
        role = {"open": OPERATOR, "submit": HUMAN, "review": REVIEWER,
                "settle": OPERATOR, "cancel": OPERATOR, "expire": OPERATOR}[op]
        require(e["actor"] == role, "wrong fixture role")
        tasks = s["tasks"]
        if op == "open":
            q, rubric, expires = e["question"], e["rubric"], e["expires"]
            require(bounded(q) and bounded(rubric), "invalid question or rubric")
            require(type(expires) is int and at < expires <= min(at + 7*DAY, 2**53-1),
                    "invalid expiration")
            require(uid == question_id(q, rubric, expires), "task ID mismatch")
            require(uid not in tasks, "duplicate task")
            require(s["available"] >= REWARD, "insufficient vault balance")
            s["available"] -= REWARD
            s["reserved"] += REWARD
            tasks[uid] = {"question": q, "rubric": rubric, "expires": expires,
                          "status": "open", "reward": REWARD}
        else:
            require(uid in tasks, "unknown task")
            t = tasks[uid]
            status = t["status"]
            require(status not in ("paid", "rejected", "cancelled", "expired"),
                    "task is terminal")
            if op == "expire":
                require(at >= t["expires"], "not expired")
                t["status"] = "expired"
            else:
                require(at < t["expires"], "task expired")
                if op == "submit":
                    require(status in ("open", "clarification"), "cannot submit")
                    require(bounded(e["answer"]), "invalid fixture answer")
                    key = digest([HUMAN, " ".join(e["answer"].split()).casefold()])
                    require(key not in s["used"], "duplicate contribution")
                    s["used"].add(key)
                    t.update(status="submitted", answer=e["answer"], contributor=HUMAN)
                elif op == "review":
                    require(status == "submitted", "no submitted contribution")
                    require(t["contributor"] != e["actor"], "self-review")
                    require(e["decision"] in ("approved", "rejected", "clarification")
                            and bounded(e["note"]), "invalid review")
                    t.update(status=e["decision"], reviewer=REVIEWER, review_note=e["note"])
                elif op == "settle":
                    require(status == "approved" and t.get("reviewer") == REVIEWER,
                            "review approval required")
                    day = at // DAY
                    require(s["days"].get(day, 0) + REWARD <= DAILY_LIMIT, "daily limit")
                    s["days"][day] = s["days"].get(day, 0) + REWARD
                    t["status"] = "paid"
                    s["reserved"] -= REWARD
                    s["paid"] += REWARD
                    receipt = {"task": uid, "recipient": HUMAN, "amount": REWARD,
                               "settled_at": at, "policy": POLICY, "mode": "SIMULATED INPI"}
                    s["receipts"].append(dict(receipt, id=digest(receipt)))
                elif op == "cancel":
                    t["status"] = "cancelled"
            if t["status"] in ("rejected", "cancelled", "expired"):
                s["reserved"] -= REWARD
                s["available"] += REWARD
        require(min(s["available"], s["reserved"], s["paid"]) >= 0
                and s["available"] + s["reserved"] + s["paid"] == INITIAL,
                "vault conservation failure")
        require(s["reserved"] == REWARD * sum(t["status"] not in
                ("paid", "rejected", "cancelled", "expired") for t in tasks.values()),
                "reservation mismatch")
        s["last_at"] = at
        self._state = s
        self._events.append(e)
        return self.report()


def demo():
    q = "Why can the German word Maus refer to an animal or an input device?"
    rubric = "Explain both senses and provide one context cue for each."
    expires = 3600
    uid = question_id(q, rubric, expires)
    events = [
        dict(op="open", actor=OPERATOR, at=1, id=uid, question=q, rubric=rubric, expires=expires),
        dict(op="submit", actor=HUMAN, at=2, id=uid,
             answer="An animal eats cheese; an input device clicks an icon."),
        dict(op="review", actor=REVIEWER, at=3, id=uid, decision="approved",
             note="Both senses and context cues supplied in this fixture."),
        dict(op="settle", actor=OPERATOR, at=4, id=uid),
    ]
    vault = Vault()
    stages = [{"stage": "initial", "available": INITIAL, "reserved": 0, "paid": 0}]
    for event in events:
        report = vault.apply(event)
        stages.append({"stage": event["op"], **{k: report[k] for k in ("available", "reserved", "paid")}})
    result = vault.report()
    require(Vault(vault.events).report() == result, "replay mismatch")
    return dict(result, stages=stages, replay_verified=True, fixture_only=True)


if __name__ == "__main__":
    print(json.dumps(demo(), indent=2, ensure_ascii=False))
