import gzip
import json

def records(path, language, reject=None):
    opener = gzip.open if str(path).endswith(".gz") else open
    with opener(path,"rt",encoding="utf-8") as stream:
        for line_no,line in enumerate(stream,1):
            entry = json.loads(line)
            if entry.get("lang_code") != language:
                continue
            word = entry.get("word")
            if not isinstance(word,str) or not word.strip():
                if reject is None:
                    raise ValueError(f"invalid word at line {line_no}")
                reject(line_no,entry,"invalid word")
                continue
            yield line_no,entry
