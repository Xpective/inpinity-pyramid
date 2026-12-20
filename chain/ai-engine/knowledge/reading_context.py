"""Private, bounded reading suggestions. No ledger access or network requests."""
import re

from knowledge import learning_core
from knowledge.word_dna import tokens

WINDOW = 128
VISIBLE = 8


def rank(books, cues, sentence):
    """Prefer a supplied context and give different sources a turn within ties."""
    groups = {}
    for book in books:
        book["matches"] = sorted(set(tokens(book["text"])) & cues)
        priority = (bool(cues and sentence in book["text"]), len(book["matches"]))
        groups.setdefault(priority, {}).setdefault(book["source"], []).append(book)
    selected = []
    for priority in sorted(groups, reverse=True):
        sources = list(groups[priority].values())
        while sources:
            for source in sources:
                selected.append(source.pop(0))
                if len(selected) == VISIBLE:
                    return selected
            sources = [source for source in sources if source]
    return selected


def suggest(language, word, sentence, books, options, contextual_options):
    """Keep verbatim spans with a single focus. Never turn overlap into a vote."""
    rows = []
    seen = {tuple(tokens(sentence))}
    ignore = set(learning_core.ARTICLES.get(language, ())) | set(tokens(word))
    if language == "de":
        ignore.update("ist sind wird war und oder für mit von aus als auf bei sich nicht auch zur zum".split())
    for book in books:
        if len(rows) == 3:
            break
        for span in re.split(r"(?<=[.!?。！？])\s+", book["text"]):
            span = span.strip()
            key = tuple(tokens(span))
            if (not 3 <= len(key) <= 100 or key in seen or len(span) > 512
                    or not span.isprintable() or "…" in span):
                continue
            try:
                _, words = learning_core.context("sense", language, word, span)
            except ValueError:
                continue
            if len(words) < 2:
                continue
            seen.add(key)
            cues = {w for w in key if len(w) >= 3} - ignore
            matches = [o for o in contextual_options(options, cues, word, span)
                       if o["cues"]]
            # Multiple possible readings stay open even when their scores differ.
            hint = matches[0] if len(matches) == 1 and not matches[0]["truncated"] else None
            rows.append(dict(sentence=span, source=book["source"], location=book["location"],
                             book_id=book["id"], sense_id=hint["id"] if hint else None,
                             sense=hint["text"] if hint else None,
                             cues=hint["cues"][:5] if hint else [], ambiguous=len(matches)>1))
            break
    return rows
