"""Read-only cross-checks. Shared evidence never counts as independent examiners."""


from knowledge import learning_core
from knowledge.word_dna import tokens


def sensitivity(report, core, human):
    """Probe a changed input, never a new lesson. Preserve the focus as one unit."""
    language, word = report["language"], report["word"]
    args = ("sense", language, word)
    sentence = report["sentence"]
    if "context" not in (report["reason"], report["personal_reason"]):
        return []
    scope, words = learning_core.context(*args, sentence)
    cue_words = [w for row in report["support"] for w in row["cues"]]
    ignore = set(tokens(word)) | {scope[2]} | set(learning_core.ARTICLES.get(language, ()))
    probes = []
    for model, name in ((core, "Lernkern"), (human, "Persönliche Erfahrung")):
        base = model.predict(*args, sentence)
        if base["reason"] != "context":
            continue
        for cue in list(dict.fromkeys(w for w in cue_words if w not in ignore and w in words))[:3]:
            variant = " ".join(w for w in words if w != cue)
            try:
                changed = model.predict(*args, variant)
            except ValueError:
                continue
            outcome = ("keine Zuordnung" if not changed["answer"] else
                       "gleiche Zuordnung" if changed["answer"] == base["answer"] else "andere Zuordnung")
            probes.append(dict(worker=name, cue=cue, outcome=outcome))
    return probes


def compare(example, official, personal, known):
    """Compare only dictionary identifiers. Notes and book excerpts are not sense IDs."""
    label = personal["answer"] or ""
    answers = {official["answer"], label[6:] if label.startswith("sense:") else None} & known
    ids = answers | ({example["sense_id"]} if example["sense_id"] else set())
    reasons = {official["reason"], personal["reason"]}
    if "conflict" in reasons or len(ids) > 1:
        return "Abweichende Zuordnungen"
    if "tie" in reasons or example["ambiguous"]:
        return "Mehrere Möglichkeiten"
    if "recall" in reasons:
        return "Bereits bekannter Satz"
    if example["sense_id"] and any(answers):
        return "Vermutung passt zum Wörterbuchhinweis"
    if "context" in reasons:
        return "Vermutung aus ähnlichem Kontext"
    return "Kein Vergleich möglich"


def review(report, core, human):
    word = report["word"]
    known = {opt["id"] for opt in report["options"]}
    candidates = []
    for index, example in enumerate(report["reading_review"]["examples"]):
        args = ("sense", report["language"], word, example["sentence"])
        result = compare(example, core.predict(*args), human.predict(*args), known)
        candidates.append(dict(index=index, result=result))
    probes = sensitivity(report, core, human)
    disputed = sum(bool(e["contested"]) for e in report["links"])
    if report["conflict"]:
        decision = "Widerspruch klären"
    elif disputed:
        decision = "Umstrittenen Verweis prüfen"
    elif any(c["result"] == "Abweichende Zuordnungen" for c in candidates):
        decision = "Abweichendes Buchbeispiel prüfen"
    elif any(p["outcome"] != "gleiche Zuordnung" for p in probes):
        decision = "Einfluss einzelner Wörter prüfen"
    elif report["question"]:
        decision = "Rückfrage beantworten"
    else:
        decision = "Bekannte Zuordnung abrufen"
    # Direct the next action to the first disagreement, leaving the quote intact.
    focus = next((c["index"] for c in candidates if c["result"] == "Abweichende Zuordnungen"), None)
    if disputed or report["conflict"]:
        focus = None
    return dict(decision=decision, probes=probes, disputed=disputed, examples=candidates, focus=focus,
                sources=len({b["sha256"] for b in report["books"]}),
                examined=report["reading_review"]["examined"],
                authorization="none", independent_exam=False, learning_mutated=False)
