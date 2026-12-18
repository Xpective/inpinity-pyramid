from pyramid_language import commitment

def evidence(payload, source, status="unreviewed"):
    if not source.strip() or status not in ("unreviewed","hypothesis","reviewed"):
        raise ValueError("invalid provenance")
    record = {"payload": payload, "source": source, "status": status}
    return {"record": record, "sha256": commitment(record)}
