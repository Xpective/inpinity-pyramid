from linguistics.alphabets import ALPHABETS
from pyramid_language import HE, GR

def exercises(script):
    table = {"he": HE, "gr": GR}[script]
    return [{"id": f"{script}-letter-{i}", "prompt": c, "answer": str(table[c]), "kind": "letter_value"}
            for i,c in enumerate(ALPHABETS[script])]
