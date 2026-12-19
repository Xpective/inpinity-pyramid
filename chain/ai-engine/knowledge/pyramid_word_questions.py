"""Read-only, deterministic review suggestions from an archived word DNA query."""
from pyramid_language import commitment

MAX_QUESTIONS=3


def reference(p):
    return dict(word=p["word"],language=p["language"],code=p["code"],
                dna_sha256=p["dna_sha256"],report_sha256=p["report_sha256"],
                index_snapshot=p["index_snapshot"],slots=p["sample"]["slots"])


def question(kind,title,prompt,observation,profiles,evidence):
    payload=dict(kind=kind,title=title,question=prompt,observation=observation,
                 words=[reference(p) for p in profiles],evidence=evidence,
                 requires_human_review=True,semantic_admitted=False,
                 reward_reserved=False)
    return dict(payload,id=commitment(["pyramid-word-question-v1",payload]))


def excerpt(p):
    # One exact archived source line, not an unbound normalized lookup.
    r=p["source_records"][0]
    glosses=[g for sense in r["senses"] for g in sense["glosses"] if g.strip()]
    return dict(word=p["word"],language=p["language"],source=r["source"],line=r["line"],
                source_sha256=r["source_sha256"],payload_sha256=r["payload_sha256"],
                text=glosses[0] if glosses else None)


def build(profiles,numeric_relation,source_links):
    if not 1<=len(profiles)<=2:
        raise ValueError("expected one or two word profiles")
    questions=[]
    for p in profiles:
        w=p["word"]
        e=excerpt(p)
        observation=(f'Der archivierte Wörterbucheintrag nennt: „{e["text"]}“.'
                     if e["text"] else "Im ausgewählten Wörterbuchauszug fehlt eine Definition.")
        questions.append(question("lexical_context","Bedeutung und Gebrauch: "+w,
            f'Welche Bedeutung hat „{w}“ in einem selbst gewählten Beispielsatz? '
            "Nenne den Satz, erkläre die Wortform und gib eine nachprüfbare Quelle an. "
            "Du kannst den vorliegenden Eintrag auch korrigieren oder den Befund offenlassen.",
            observation,[p],[e]))
    if len(profiles)==1:
        p=profiles[0]
        questions.append(question("exact_path","Buchstabenpfad: "+p["word"],
            "Ergeben die ausgewählten Pi/Phi-Ziffern in Leserichtung tatsächlich den vollständigen "
            "Buchstabencode? Beschreibe die Gruppierung der Ziffern und gegebenenfalls einen Fehler.",
            f'{p["word"]}: Code {p["code"]}, Summe {p["encoding"]["sum"]}. '
            "Ein Zahlentreffer belegt keine Wortbedeutung.",[p],[]))
    else:
        a,b=profiles
        relation=numeric_relation or {}
        geometry=relation.get("geometry")
        observations=[]
        if geometry:
            observations.append(f'{geometry["length"]} gemeinsame aufeinanderfolgende Slots, '
                                f'{geometry["equal_digit_slots"]} gleiche Ziffern dort')
        if relation.get("code_relation"):
            observations.append("eine Beziehung der vollständigen Zahlencodes")
        if relation.get("shared_sums"):
            observations.append("gemeinsame Summe: "+", ".join(map(str,relation["shared_sums"])))
        observation=("Mathematisch: "+"; ".join(observations)+". " if observations else
                     "Keine der untersuchten mathematischen Beziehungen gefunden. ")
        observation+=("Direkte sprachliche Angaben stehen in den ausgewählten Quellen."
                      if source_links else "Keine direkte sprachliche Beziehung in den begrenzten Auszügen gefunden.")
        names={"listed_form":"aufgeführte Wortform","form_of":"Grundform laut Quelle",
               "listed_translation":"aufgeführte Übersetzung"}
        evidence=[excerpt(a),excerpt(b)]
        for link in source_links[:2]:
            evidence.append(dict(word=link["first"],language=link["first_language"],
                source=link["source"],line=link["line"],source_sha256=link["source_sha256"],
                text=link["first"]+" → "+link["second"]+" · "+names.get(link["kind"],link["kind"])))
        questions.insert(0,question("relation_review",a["word"]+" ↔ "+b["word"],
            f'Welche tatsächliche sprachliche Beziehung besteht zwischen „{a["word"]}“ und „{b["word"]}“, '
            "falls überhaupt eine besteht? Prüfe die Quellen, nenne einen Beleg oder Gegenbeleg "
            "und unterscheide die sprachliche Beziehung von den Zahlen- und Slotübereinstimmungen.",
            observation,profiles,evidence))
    return questions[:MAX_QUESTIONS]
