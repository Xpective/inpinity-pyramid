from linguistics.alphabets import profile

def exercises(entries):
    return [{"id": e["id"]+"-sum", "prompt": e["word"], "answer": str(profile(e["word"],e["script"])["sum"]), "kind": "word_value"} for e in entries]
