import gzip
import json

def records(path, language):
    opener = gzip.open if str(path).endswith(".gz") else open
    with opener(path,"rt",encoding="utf-8") as stream:
        for line_no,line in enumerate(stream,1):
            entry = json.loads(line)
            if entry.get("lang_code") != language:
                continue
            word = entry.get("word")
            if not isinstance(word,str) or not word.strip():
                raise ValueError(f"invalid word at line {line_no}")
            yield line_no,entry
