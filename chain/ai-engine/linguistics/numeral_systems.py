from linguistics.alphabets import profile
import unicodedata

def encode(word,system):
    if system in ("he","gr"):
        return profile(word,system)
    alphabet = {"latin-ordinal":"abcdefghijklmnopqrstuvwxyz","russian-ordinal":"абвгдеёжзийклмнопрстуфхцчшщъыьэюя"}[system]
    chars = unicodedata.normalize("NFC",word).lower()
    if not chars or any(c not in alphabet for c in chars):
        raise ValueError("unsupported character; explicit transliteration required")
    values = [alphabet.index(c)+1 for c in chars]
    return {"system":system,"values":values,"sum":sum(values),"digits":"".join(map(str,values))}
