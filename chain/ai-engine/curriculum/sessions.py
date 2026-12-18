"""Session identity and replay protection for the local evidence ledger."""
import json
import re
from pyramid_language import commitment

SOURCE = "semantic_learning/v2"

def claim_for(session_id, report):
    if not isinstance(session_id, str) or not re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}", session_id):
        raise ValueError("invalid session ID")
    return {"kind":"source_recall_session", "session_id":session_id,
            "curriculum_sha256":report["curriculum_sha256"],
            "evaluation_sha256":commitment(report)}

def record_session(memory, session_id, report):
    claim=claim_for(session_id, report)
    # Serialize writers before checking uniqueness.
    memory.db.execute("BEGIN IMMEDIATE")
    try:
        memory.checkpoint()
        for digest,payload in memory.db.execute("SELECT digest,payload FROM evidence ORDER BY seq"):
            record=json.loads(payload)
            old=record["claim"]
            if record["source"]==SOURCE and old.get("session_id")==session_id:
                if old!=claim:
                    raise ValueError("session ID already used with different content")
                memory.db.commit()
                return digest
        return memory.append(claim,SOURCE)
    except BaseException:
        memory.db.rollback()
        raise
