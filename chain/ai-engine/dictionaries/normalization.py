import unicodedata

def normalize(word):
    return unicodedata.normalize("NFC",word).casefold().strip()
