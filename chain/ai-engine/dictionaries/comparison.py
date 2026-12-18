def compare(hits):
    """Keep definitions separate; equality is not independent confirmation."""
    return [{"source":h["source"],"line":h["line"],"senses":h["entry"].get("senses",[])} for h in hits]
