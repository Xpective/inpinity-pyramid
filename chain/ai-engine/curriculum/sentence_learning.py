"""Token classification exercises from explicit annotations."""
def exercise(identifier, tokens, labels):
    if not tokens or len(tokens) != len(labels):
        raise ValueError("token/label mismatch")
    return {"id": identifier, "prompt": " ".join(tokens), "answer": " ".join(labels), "kind": "token_pos"}
