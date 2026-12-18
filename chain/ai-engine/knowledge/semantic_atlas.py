from linguistics.numeral_systems import encode
from knowledge_search import search

def locate(word,system,pi,phi,rows=100,limit=5):
    encoding=encode(word,system)
    return {"word":word,"system":system,"encoding":encoding,
            "matches":list(search(pi,phi,encoding["digits"],rows=rows,limit=limit)),
            "status":"numeric hypothesis"}
