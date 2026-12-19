"""Read-only word explanations for numeric research, separate from archived evidence."""
from contextlib import closing
from pathlib import Path
import unicodedata

from knowledge import numeric_index as ni, dictionary_reverse as dr
from pyramid_language import commitment

LANGUAGES = ("de", "grc", "he")
DISPLAY = 12


def letters(word, encoding):
    chars = encoding.get("letters")
    if chars is None:
        chars = list(unicodedata.normalize("NFC",word).lower())
    if len(chars) != len(encoding["values"]):
        raise ValueError("letter/value mismatch")
    return [dict(letter=c,value=v) for c,v in zip(chars,encoding["values"])]


def build(dictionary,index,target):
    if (not isinstance(target,str) or not 1<=len(target)<=384
            or not target.isascii() or not target.isdigit()):
        raise ValueError("invalid numeric target")
    groups=[]
    for language in LANGUAGES:
        source=dictionary.execute("SELECT id FROM dictionary_sources WHERE language=? ORDER BY id LIMIT 1",
                                  (language,)).fetchone()
        if source is None:
            groups.append(dict(language=language,available=False,reason="no_dictionary_source"))
            continue
        info=ni.source_info(dictionary,language,source[0])
        state=ni.progress(index,info)
        if not state["initialized"]:
            groups.append(dict(language=language,available=False,reason="index_not_built"))
            continue
        result=ni.lookup(dictionary,index,info,target)
        rows=[dict(x,code=x["encoding"]["digits"]) for x in result["results"]]
        words=dr.group_entries(rows)
        # Exact concatenation first, then original source order. No semantic ranking.
        words.sort(key=lambda w:("digits" not in w["fields"],w["line"]))
        selected=[]
        for w in words[:DISPLAY]:
            selected.append(dict(w,letters=letters(w["word"],w["encoding"]),system=info["system"]))
        groups.append(dict(info,available=True,index_progress=state,
                           scanned_match_entries=len(rows),displayed_words=selected,
                           truncated=len(words)>DISPLAY or result["next_after_line"] is not None))
    report=dict(schema=1,kind="inpinity-pyramid-word-context",target=target,groups=groups,
                local_only=True,learning_mutated=False,consensus_mutated=False,
                reward_reserved=False,semantic_evidence=False)
    return dict(report,report_sha256=commitment(report))


def run(home,target):
    home=Path(home)
    if not (home/"dictionaries.sqlite").is_file() or not (home/"numeric-index"/"index.sqlite").is_file():
        raise ValueError("build the local numeric index first")
    with closing(ni.readonly(home/"dictionaries.sqlite")) as dictionary, \
         closing(ni.readonly(home/"numeric-index"/"index.sqlite")) as index:
        return build(dictionary,index,target)
