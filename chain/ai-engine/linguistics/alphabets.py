import unicodedata
from pyramid_language import HE, GR
ALPHABETS = {"he":"אבגדהוזחטיכלמנסעפצקרשת","gr":"ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩ"}
def profile(text, script):
    table = {"he":HE,"gr":GR}[script]
    chars = [c for c in unicodedata.normalize("NFD",text.upper()) if not unicodedata.combining(c) and not c.isspace()]
    if not chars or any(c not in table for c in chars):
        raise ValueError("unsupported text")
    values = [table[c] for c in chars]
    return {"letters":chars,"values":values,"sum":sum(values),"digits":"".join(map(str,values))}
