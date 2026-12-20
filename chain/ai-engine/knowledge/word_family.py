"""Bounded, local exploration of explicit dictionary references."""
from contextlib import closing, nullcontext
from dictionaries.normalization import normalize
from knowledge import numeric_index, word_coach
from knowledge.semantic_bridge import lookup
from knowledge.word_dna import tokens

MAX_WORDS = 12
FIRST_LEVEL = 8


def candidates(entries):
    """Prioritize base forms and derivations over semantic neighbours and inflections."""
    for entry in entries:
        for word in entry["bases"]:
            yield "Grundform", word, entry["origin"]
    for kind in ("Ableitung", "Verwandter Eintrag", "Synonym", "Gegenwort", "Oberbegriff", "Unterbegriff"):
        for entry in entries:
            for link in entry["relations"]:
                if link["kind"] == kind:
                    yield kind, link["word"], entry["origin"]
    for entry in entries:
        for word in entry["forms"]:
            yield "Wortform", word, entry["origin"]


def explore(home, db, word, language, entries, read_entries):
    seen = {normalize(word)}
    rows = []
    limited = False
    path = home / "word-coach" / "sources.sqlite"
    with closing(numeric_index.readonly(path)) if path.is_file() else nullcontext() as books:
        queue = [(word, entries, 1)]
        for parent, sources, depth in queue:
            for kind, term, origin in candidates(sources):
                if not isinstance(term, str) or not term.isprintable():
                    continue
                term = term.strip()
                key = normalize(term)
                if key in seen or len(term)>64 or not tokens(term):
                    continue
                if len(rows) >= (FIRST_LEVEL if depth == 1 else MAX_WORDS):
                    limited = True
                    break
                seen.add(key)
                matches = lookup(db, term, language, 4)
                excerpt = next((dict(text=g[:280], source=m["source"], line=m["line"],
                                     digest=m["source_sha256"], word=m["word"])
                                for m in matches for sense in m["senses"]
                                for g in sense.get("glosses") or [] if isinstance(g,str) and g.strip()), None)
                hits = word_coach.search_books(books, term, limit=1) if books is not None else []
                book = hits[0] if hits else None
                if book:
                    book["text"] = book["text"][:280]
                rows.append(dict(word=term, parent=parent, depth=depth, relation=kind,
                                 origin=origin, definition=excerpt, book=book))
                if depth == 1 and kind in ("Grundform","Ableitung","Verwandter Eintrag") and matches:
                    queue.append((term, read_entries(db, matches), 2))
    return dict(rows=rows, limited=limited)


def questions(data):
    """No answer or affiliation is inferred from a missing result."""
    items = []
    word = data["word"]
    if data["conflict"]:
        items.append(dict(word=word, text=f"Welche beiden Beispiele erklären die widersprüchlichen Angaben zu „{word}“?"))
    if not (data["senses"] or data["books"] or data["learned"] or data["local"]):
        items.append(dict(word=word, text=f"In welchem Satz hast du „{word}“ gefunden?"))
    for row in data["lexical"]["family"]["rows"]:
        if not (row["book"] or row["definition"]):
            target = row["word"]
            items.append(dict(word=target, text=f"Zu „{target}“ gibt es einen Verweis von „{row['parent']}“. Wie verwendest du „{target}“?"))
    return items[:3]
