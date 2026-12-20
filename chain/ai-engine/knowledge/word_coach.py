"""Local retrieval and feedback. Keep calculations, citations and experience distinct."""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3

from knowledge import coach_workers, learning_core, links, pyramid_lab, pyramid_sense_catalog, reading_context, research
from knowledge import pyramid_word_dna as dna, numeric_index as ni
from knowledge.pyramid_sense_context_audit import inspect
from knowledge.semantic_bridge import lookup
from knowledge.sense_graph import graph
from knowledge.word_dna import tokens
from linguistics.numeral_systems import encode
from pyramid_language import commitment, load_genesis

FIELDS = {
    "Kunst": "kunst malerei aquarell impressionismus expressionismus kubismus pointillismus perspektive schraffur farbkreis landschaftsmalerei bildkomposition",
    "Physik": "kraft energie masse beschleunigung trägheit bewegung spannung strom physik gravitation",
    "Chemie": "atom molekül reaktion element sauerstoff wasserstoff chemie säure verbindung",
    "Mathematik": "gleichung zahl algebra summe funktion mathematik bruch produkt",
    "Geometrie": "radius kreis kreises durchmesser dreieck geometrie umfang winkel fläche",
    "Geographie": "land staat insel inselstaat stadt fluss hauptstadt geographie kontinent",
    "Astronomie": "planet stern sonne mond galaxie umlaufbahn astronomie sternbild",
    "Biologie": "säugetier tier nager zelle pflanze biologie bakterien",
    "Informatik": "computer eingabegerät software tastatur informatik programm",
}


def subjects(text):
    terms = set(tokens(text))
    return {name: sorted(terms.intersection(keys.split())) for name, keys in FIELDS.items()
            if terms.intersection(keys.split())}


def store(home):
    folder = home / "word-coach"
    folder.mkdir(mode=0o700, parents=True, exist_ok=True)
    return sqlite3.connect(folder / "sources.sqlite")


def passages(path):
    """Plain UTF-8 lines or the existing importers.pdf_pages JSONL format."""
    digest = hashlib.sha256()
    with path.open("rb") as f:
        for i, raw in enumerate(f, 1):
            if len(raw) > 4_000_000:
                raise ValueError("source line too long")
            digest.update(raw)
            text = raw.decode("utf-8-sig")
            locator = f"Zeile {i}"
            if path.suffix.lower() == ".jsonl":
                page = json.loads(text)
                if (not isinstance(page, dict) or not isinstance(page.get("text"), str)
                        or type(page.get("scan_page")) is not int or "text_sha256" not in page):
                    raise ValueError("invalid extracted page")
                text = page["text"]
                if (page["scan_page"] != i or
                        hashlib.sha256(text.encode()).hexdigest() != page["text_sha256"]):
                    raise ValueError("invalid extracted page")
                locator = f"Scanseite {i}"
            clean = " ".join(text.split())
            for start in range(0, len(clean), 1800):
                yield locator, clean[start:start+2000], digest


def index_book(home, path, source):
    learning_core.checked(source, 128)
    if path.suffix.lower() not in (".txt", ".md", ".jsonl"):
        raise ValueError("expected UTF-8 TXT, MD or extracted JSONL")
    with closing(store(home)) as db, db:
        db.execute("CREATE TABLE IF NOT EXISTS books(source TEXT PRIMARY KEY,digest TEXT UNIQUE)")
        db.execute("CREATE VIRTUAL TABLE IF NOT EXISTS passages USING fts5(source UNINDEXED,location UNINDEXED,body)")
        checksum = hashlib.sha256()
        with path.open("rb") as f:
            for chunk in iter(lambda: f.read(65536), b""):
                checksum.update(chunk)
        sha = checksum.hexdigest()
        db.execute("BEGIN IMMEDIATE")
        if db.execute("SELECT 1 FROM books WHERE source=? AND digest=?", (source, sha)).fetchone():
            return dict(source=source, sha256=sha, added=False)
        db.execute("INSERT INTO books VALUES (?,?)", (source, sha))
        count = 0
        for location, text, digest in passages(path):
            db.execute("INSERT INTO passages VALUES (?,?,?)", (source, location, text))
            count += 1
        if not count or digest.hexdigest() != sha:
            raise ValueError("empty or changed source")
        return dict(source=source, sha256=sha, added=True, passages=count)


def search_books(db, word, limit=8):
    if not db.execute("SELECT 1 FROM sqlite_master WHERE name='books'").fetchone():
        return []
    query = '"' + word.replace('"', '""') + '"'
    rows = db.execute("""SELECT p.source,location,b.digest,
        snippet(passages,2,'','',' … ',36) FROM passages p
        JOIN books b ON p.source=b.source WHERE passages MATCH ?
        ORDER BY rank,p.rowid LIMIT ?""", (query,limit))
    return [dict(source=s, location=l, sha256=h, text=t[:600], fields=subjects(t[:600]))
            for s, l, h, t in rows]


def genesis():
    pi, phi = load_genesis()
    if commitment([pi[:900], phi[:900]]) != research.PREFIX:
        raise ValueError("genesis prefix mismatch")
    streams = (pi[:1000000], phi[:1000000])
    return streams, commitment(streams)


def measure(db, board, language, word):
    system = pyramid_lab.SYSTEMS.get(language)
    if not system:
        return None
    try:
        values = encode(word, system)
    except (ValueError, KeyError):
        return None
    streams, binding = board
    digits = values["digits"]
    if not digits or not digits.isascii() or not digits.isdigit():
        return None
    # Row-major forward streams only. No conversion of a match into a meaning.
    first = {}
    for name, stream in zip(("pi", "phi"), streams):
        start = stream.find(digits)
        first[name] = pyramid_lab.coordinate(start+1) if start >= 0 else None
    fact = dict(policy="forward-stream-v1", genesis=binding, slots=len(streams[0]),
                language=language, word=word, system=system, digits=digits,
                total=values["sum"], first=first)
    db.execute("CREATE TABLE IF NOT EXISTS measurements(id TEXT PRIMARY KEY, payload TEXT)")
    key = commitment(fact)
    inserted = db.execute("INSERT OR IGNORE INTO measurements VALUES (?,?)",
                          (key, json.dumps(fact, ensure_ascii=False))).rowcount
    return dict(fact, id=key, added=bool(inserted))


def archived_path(home, board, language, word, fact):
    """Reuse current Word DNA archive validation, without creating any files."""
    result = dict(status="unavailable", scope="code window of current snapshot",
                  profile=None, source_verified=False, semantic_evidence=False)
    if language not in dna.nw.LANGUAGES or fact is None:
        return dict(result, status="unsupported")
    paths = (home/"dictionaries.sqlite", home/"numeric-index"/"index.sqlite",
             home/"pyramid-discoveries"/"register.sqlite")
    if not all(p.is_file() for p in paths):
        return result
    pi, phi = board[0]
    with closing(ni.readonly(paths[0])) as db, closing(ni.readonly(paths[1])) as index, \
         closing(ni.readonly(paths[2])) as reg:
        try:
            _, profile, scope = dna.find(db, index, reg, pi, phi, language, word)
        except ValueError as exc:
            if str(exc) == "word missing or ambiguous in archived code window; use exact spelling":
                return dict(result, status="missing_or_ambiguous")
            if str(exc) in ("dictionary source unavailable", "build numeric index first"):
                return result
            raise
    if profile["word"] != word:
        return dict(result, status="spelling_differs", archived_spelling=profile["word"])
    if (profile["language"] != language or profile["code"] != fact["digits"]
            or profile["encoding"]["sum"] != fact["total"]):
        raise ValueError("archive measurement mismatch")
    return dict(result, status="found", profile={k:profile[k] for k in (
                "word","language","code","encoding","letters","sample",
                "report_sha256","index_snapshot")},
                examined_pages=scope["examined_pages"], saved_pages=scope["saved_pages"])


def discover(home, language):
    catalog = pyramid_sense_catalog.run(home, [language])
    board = genesis()
    group = catalog["groups"][0]
    items = []
    with closing(store(home)) as db, db:
        for row in group["items"]:
            fact = measure(db, board, language, row["word"])
            if not fact or fact["digits"] != row["code"]:
                raise ValueError("inconsistent discovery")
            items.append(dict(word=row["word"], senses=row["sense_count"],
                              code=row["code"], added=fact["added"]))
    return dict(kind="word-coach-discovery", language=language, items=items,
                examined=group["examined_words"], pages=group["examined_pages"],
                learning_mutated=False, real_payment=False)


def dictionary_bundle(home, language, word):
    """Bounded, source-linked readable dictionary data. No guessed translations."""
    path = home / "dictionaries.sqlite"
    empty = dict(status="not_installed", options=[], entries=[], translations=[])
    if not path.is_file():
        return empty
    def strings(values, limit=6, size=240):
        return [v[:size] for v in values if isinstance(v,str) and v.strip()][:limit]
    def glosses(sense):
        return strings(sense.get("glosses", []), 6, 400)
    def origin(entry):
        return {k:entry[k] for k in ("source","line","source_sha256","language","word","attribution")}
    with closing(ni.readonly(path)) as db:
        entries = lookup(db, word, language, 20)
        options, readable, translations = [], [], []
        seen = set()
        for entry in entries:
            for node in graph([entry])["nodes"]:
                if node["kind"] != "sense":
                    continue
                sense = node["sense"]
                full = " · ".join(g for g in sense.get("glosses", []) if isinstance(g,str) and g.strip())
                if full:
                    examples = strings([e.get("text") if isinstance(e,dict) else e
                                        for e in sense.get("examples",[])], 3, 400)
                    options.append(dict(id=node["id"], text=full[:400], truncated=len(full)>400,
                                        origin=node["origin"], pos=entry.get("pos"), examples=examples))
            if len(readable)<8:
                etymology=entry.get("etymology_text")
                readable.append(dict(origin=origin(entry), pos=entry.get("pos"),
                    forms=strings([f.get("form") for f in entry["forms"] if isinstance(f,dict)]),
                    pronunciations=strings([s.get("ipa") for s in entry["sounds"] if isinstance(s,dict)]),
                    etymology=etymology[:600] if isinstance(etymology,str) else None))
            for t in entry["translations"]:
                if len(translations)>=12:
                    break
                if not isinstance(t,dict):
                    continue
                code, target = t.get("code"), t.get("word")
                if (code not in {"de","en","el","grc","he","ru","la","arc","got","goh","gmh"}
                        or code==language or not isinstance(target,str) or not target.strip()
                        or len(target)>64 or not target.isprintable() or not tokens(target)):
                    continue
                sense=t.get("sense") if isinstance(t.get("sense"),str) else ""
                key=(code,target,sense)
                if key in seen:
                    continue
                seen.add(key)
                definitions=[]
                for other in lookup(db,target,code,3):
                    for definition in other["senses"]:
                        for text in glosses(definition):
                            if len(definitions)<3:
                                definitions.append(dict(text=text,origin=origin(other)))
                translations.append(dict(language=code,word=target,sense=sense[:240],
                    origin=origin(entry),definitions=definitions,
                    lookup_available=bool(tokens(target)) and target==target.strip(),
                    status="source_listed_translation"))
    return dict(status="found" if entries else "not_found",options=options[:32],
                entries=readable,translations=translations)


def resolve_sense(home, language, word, identifier):
    """Only show a gloss if its source-addressed sense ID matches exactly."""
    path = home / "dictionaries.sqlite"
    if not identifier or not path.is_file():
        return None
    with closing(ni.readonly(path)) as db:
        for entry in lookup(db, word, language, 100):
            for node in graph([entry])["nodes"]:
                if node["kind"] == "sense" and node["id"] == identifier.removeprefix("sense:"):
                    glosses = [g[:400] for g in node["sense"].get("glosses", []) if isinstance(g,str) and g.strip()]
                    if glosses:
                        return dict(sense=node["id"], glosses=glosses[:3], origin=node["origin"])
    return None


def reading(home, language, word):
    learning_core.checked(word, 64)
    path = home/"word-coach"/"sources.sqlite"
    books = []
    if path.is_file():
        with closing(ni.readonly(path)) as db:
            books = search_books(db, word)
    options = dictionary_bundle(home, language, word)["options"]
    return dict(word=word, language=language, books=books[:4], options=options[:3])


def dictionary(home, language, word):
    return dictionary_bundle(home, language, word)["options"]


def teaching_context(core, language, word, sentence):
    """Reuse the coverage audit. Lexical overlap is not proof of the selected meaning."""
    audit = inspect(core, language, word, sentence)
    return [dict(sentence=core.events[row["ids"][0]]["sentence"],
                 cues=row["matched_tokens"], missing=row["uncovered_tokens"])
            for row in audit["supporting_contexts"][:3]]


def explain_text(word, preferred, conflict, exact, books, options):
    if conflict:
        return f"Ich habe zu „{word}“ widersprüchliche Hinweise und lasse die Zuordnung offen."
    if preferred:
        prefix = "Für diesen Satz kenne ich" if exact else "Aus ähnlichen Beispielen vermute ich"
        return f"{prefix} für „{word}“ die Lesart „{preferred}“."
    if books:
        top = books[0]
        return (f"Für „{word}“ fehlt mir eine bestätigte Lesart. Eine passende Stelle finde ich "
                f"in {top['source']} ({top['location']}).")
    if len(options) == 1:
        return f"Das Wörterbuch nennt für „{word}“ die Lesart „{options[0]['text']}“. Passt sie hier?"
    if options:
        shortlist = " / ".join(o["text"][:160] for o in options[:3])
        return (f"Für „{word}“ finde ich mehrere Lesarten, zum Beispiel: {shortlist}. "
                "Ich brauche den Unterschied im Gebrauch.")
    return f"Für „{word}“ finde ich in meinen lokalen Quellen noch keine Erklärung."


def contextual_options(options, cues, word, sentence):
    """Show distinctive lexical hints without turning overlap into a lesson."""
    import collections
    hints = []
    for option in options:
        evidence = [option["text"], *(example for example in option["examples"]
                                      if tokens(example) != tokens(sentence))]
        hints.append((set(tokens(" ".join(evidence))) & cues) - set(tokens(word)))
    counts = collections.Counter(term for group in hints for term in group)
    rows = [dict(option, cues=sorted(term for term in group if counts[term] == 1))
            for option,group in zip(options,hints)]
    return sorted(rows, key=lambda row: -len(row["cues"]))


def explain(home, language, word, sentence, *, pin=None, choice=None, experience=None):
    """Resolve current evidence again before admitting one explicitly confirmed example."""
    if language not in {"de","en","el","grc","he","ru","la","arc","got","goh","gmh"}:
        raise ValueError("unsupported language")
    learning_core.checked(word, 64)
    args = ("sense", language, word, sentence)
    context = learning_core.context(*args)
    official = home / "learning-core" / "lessons.sqlite"
    personal = home / "word-coach" / "experience.sqlite"
    core = learning_core.transact(official)[0]
    human = learning_core.transact(personal)[0]
    network = links.load(official.with_name("links.sqlite"))
    claims = network.query(word, language)["links"][:8]
    dictionary_data = dictionary_bundle(home, language, word)
    options = dictionary_data["options"]
    word_only = len(context[1]) == 1
    board = genesis()
    with closing(store(home)) as db, db:
        books = search_books(db, word, limit=reading_context.WINDOW + 1)
        fact = measure(db, board, language, word)
    archive = archived_path(home, board, language, word, fact)
    # Rank only the retrieved excerpts. The rank never votes on a sense.
    cues = set(context[1]) - {context[0][2]} - set(learning_core.ARTICLES.get(language, ()))
    options = contextual_options(options, cues, word, sentence)
    examined = min(len(books), reading_context.WINDOW)
    limited = len(books) > examined
    books = reading_context.rank(books[:examined], cues, sentence)
    for book in books:
        book["id"] = commitment(["book-passage-v1", book["sha256"], book["location"], book["text"]])
    reading_review = dict(examined=examined, limited=limited,
                          examples=reading_context.suggest(language, word, sentence, books,
                                                           options, contextual_options))
    predicted = core.predict(*args)
    feedback = human.predict(*args)
    preview = commitment(["word-coach-v3", args, core.head, human.head, network.head,
                          dictionary_data, books, fact and fact["id"], archive])
    if pin is not None:
        if pin != preview or bool(choice) == bool(experience):
            raise ValueError("changed preview or invalid selection")
        if experience:
            label = "note:" + learning_core.checked(experience, 120)
        elif any(b["id"] == choice for b in books):
            label = "book:" + choice
        elif any(o["id"] == choice and not o["truncated"] for o in options):
            label = "sense:" + choice
        else:
            raise ValueError("unknown or shortened selection")
        item = dict(task="sense", language=language, word=word, sentence=sentence,
                    source="local-coach", label=label)
        if human.labels(context) == {label}:
            raise ValueError("already confirmed")
        item["id"] = commitment([preview, item])
        learning_core.transact(official, expected=core.head)
        links.load(official.with_name("links.sqlite"), expected=network.head)
        human, _ = learning_core.transact(personal, [item], expected=human.head)
        feedback = human.predict(*args)
    elif choice or experience:
        raise ValueError("confirmation required")

    def gloss(sid):
        visible = next((o["text"] for o in options if o["id"] == sid), None)
        if visible or not sid:
            return visible
        match = resolve_sense(home, language, word, sid)
        return " · ".join(match["glosses"]) if match else None

    answer = feedback["answer"] or ""
    cited = next((b for b in books if "book:"+b["id"] == answer), None)
    if not cited and answer.startswith("book:"):
        # A newer book can displace an old selection from the eight visible hits.
        with closing(store(home)) as db:
            for candidate in search_books(db, word, limit=256):
                digest = commitment(["book-passage-v1", candidate["sha256"],
                                     candidate["location"], candidate["text"]])
                if answer == "book:" + digest:
                    cited = candidate
                    break
    if cited:
        local = f"{cited['text']} ({cited['source']}, {cited['location']})"
    elif answer.startswith("note:"):
        local = answer[5:]
    else:
        local = gloss(answer.removeprefix("sense:"))
    learned = gloss(predicted["answer"])
    # A note or citation may complement an existing dictionary sense.
    conflict = (predicted["reason"] == "conflict" or
                bool(answer.startswith("sense:") and learned and predicted["answer"] != answer[6:]))
    exact = bool((local and feedback["reason"] == "recall") or
                 (learned and predicted["reason"] == "recall"))
    preferred = learned if learned and predicted["reason"] == "recall" and feedback["reason"] != "recall" else (local or learned)
    primary = teaching_context(core, language, word, sentence)
    personal_examples = teaching_context(human, language, word, sentence)
    relevant = personal_examples if local else primary
    # Ignore standalone articles only in the follow-up wording, not the audit.
    missing = [w for w in relevant[0]["missing"] if w not in learning_core.ARTICLES.get(language, ())] if relevant else []
    if answer and not local:
        question = "Meine frühere Auswahl ist in den aktuellen Quellen nicht mehr sichtbar. Welche gilt jetzt?"
    elif conflict:
        question = f"Zu „{word}“ gibt es abweichende Angaben. Welches Beispiel grenzt die Bedeutungen ab?"
    elif (local or learned) and not exact and missing:
        detail = " · ".join(missing[:4])
        question = f"Mein ähnlichstes Beispiel deckt „{detail}“ nicht ab. Ändert das die Bedeutung von „{word}“?"
    elif local or learned:
        question = None if exact else (
            f"Passt die vermutete Bedeutung von „{word}“ auch in diesem neuen Satz?")
    elif len(options) > 1 and len(options[0]["cues"]) > len(options[1]["cues"]):
        detail = " · ".join(options[0]["cues"][:4])
        question = f'„{detail}“ passt eher zu „{options[0]["text"][:150]}“. Meinst du diese Lesart von „{word}“?'
    elif len(options) > 1:
        question = f"Welche Lesart von „{word}“ meinst du in diesem Satz?"
    elif options or books:
        question = f"Wie würdest du „{word}“ in diesem Zusammenhang mit eigenen Worten erklären?"
    else:
        question = f"Wo ist dir „{word}“ begegnet und was bedeutet es dort?"
    report = dict(kind="word-coach", language=language, word=word, sentence=sentence,
                explanation=explain_text(word, preferred, conflict, exact, books, options),
                support=primary + personal_examples, reading_review=reading_review,
                preview=None if pin else preview, options=options, books=books, measurement=fact,
                archive=archive, word_only=word_only, dictionary_data=dictionary_data,
                links=claims, learned=learned, reason=predicted["reason"], local=local,
                personal_reason=feedback["reason"], conflict=conflict, question=question,
                fields=subjects(sentence), experience_count=len(human.events),
                experience_changed=bool(pin), learning_mutated=bool(pin), main_ledger_changed=False, real_payment=False,
                source_verified=False, consensus_mutated=False)
    report["review"] = coach_workers.review(report, core, human)
    return report
