def analyze(tokens, lexicon, script):
    index = {e["word"]:e for e in lexicon if e["script"]==script}
    return [{"token":t,"known":t in index,"pos":index[t]["pos"] if t in index else None} for t in tokens]
