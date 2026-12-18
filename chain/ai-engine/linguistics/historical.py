def annotation(word,language,period,source,page):
    if not all(isinstance(v,str) and v.strip() for v in (word,language,period,source,page)):
        raise ValueError("historical annotation requires source and page")
    return {"word":word,"language":language,"period":period,"source":source,"page":page,"status":"unreviewed"}
