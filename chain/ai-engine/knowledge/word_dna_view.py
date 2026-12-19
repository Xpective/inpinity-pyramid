"""Bounded, human-readable projections of existing Word DNA layers.

Source strings remain in their original language. No new lexical claims.
The original DNA and layer commitments are not modified.
"""
LIMIT=6
TEXT_LIMIT=400
POS={"name":"Eigenname","noun":"Substantiv","verb":"Verb","adj":"Adjektiv",
     "adv":"Adverb","pron":"Pronomen","prep":"Präposition","conj":"Konjunktion"}
TAGS={"genitive":"Genitiv","singular":"Singular","plural":"Plural",
      "nominative":"Nominativ","accusative":"Akkusativ","dative":"Dativ",
      "masculine":"Maskulinum","feminine":"Femininum","neuter":"Neutrum"}
LANG={"de":"Deutsch","en":"Englisch","la":"Lateinisch","he":"Hebräisch",
      "el":"Griechisch","grc":"Altgriechisch","ru":"Russisch"}


def clip(s):
    if not isinstance(s,str):
        return ""
    return s if len(s)<=TEXT_LIMIT else s[:TEXT_LIMIT]+" …"


def strings(items):
    return [v for v in items if isinstance(v,str) and v.strip()] if isinstance(items,list) else []


def item(label,text,origin=None):
    result=dict(label=label,text=clip(text))
    if origin:
        result["source"]=origin["source"]
        result["line"]=origin["line"]
    return result


def section(summary,items):
    return dict(summary=summary,items=items[:LIMIT],item_count=len(items),
                truncated=len(items)>LIMIT)


def form_targets(records):
    for record in records:
        for form in record["form_of"]:
            target=form["target"]
            if isinstance(target,dict) and isinstance(target.get("word"),str):
                yield item("Grundform laut Quelle",target["word"],record["origin"])


def build(dna,encoding):
    l=dna["layers"]
    result={}
    senses=[n for n in l["senses"]["nodes"] if n["kind"]=="sense"]
    lexical=[n for n in l["senses"]["nodes"] if n["kind"]=="lexical_entry"]
    items=[]
    for n in senses:
        sense=n["sense"]
        tags=strings(sense.get("tags",[]))
        label="Bedeutung"+(" · "+", ".join(TAGS.get(t,t) for t in tags) if tags else "")
        for gloss in strings(sense.get("glosses",[])):
            items.append(item(label,gloss,n["origin"]))
        for ex in sense.get("examples") or []:
            text=ex.get("text") if isinstance(ex,dict) else ex
            if isinstance(text,str) and text.strip():
                items.append(item("Beispielsatz laut Quelle",text,n["origin"]))
    result["senses"]=section(
        f"{len(senses)} Bedeutungsdatensätze aus {len(lexical)} nachgeschlagenen Einträgen. Originaltexte, nicht unabhängig geprüft.",items)
    morph=l["morphology"]
    forms=[]
    for n in morph["lemmas"]:
        pos=n.get("pos")
        forms.append(item("Wortart",n["word"]+" · "+(POS.get(pos,pos) if isinstance(pos,str) and pos else "nicht angegeben"),n))
    forms.extend(form_targets(l["roots"]["entries"]))
    for f in morph["forms"]:
        tags=", ".join(TAGS.get(t,t) for t in f["tags"])
        forms.append(item("Aufgeführte Wortform",f["word"]+(" · "+tags if tags else ""),f["origin"]))
    result["morphology"]=section(f"{len(morph['forms'])} aufgeführte Wortformen; Grundformen und Wortarten stammen aus den Quellen.",forms)
    phon=l["phonetics"]
    sounds=[item("IPA",r["ipa"],r["origin"]) for r in phon["pronunciations"]]
    for r in phon["other_sounds"]:
        v=r["source_value"]
        for key,label in (("enpr","Aussprache (enPR)"),("rhymes","Reim"),("homophones","Gleichlautende Wörter"),("audio","Audiodatei laut Quelle")):
            value=v.get(key)
            text=value if isinstance(value,str) else ", ".join(strings(value))
            if text:
                sounds.append(item(label,text,r["origin"]))
    result["phonetics"]=section(
        f"{len(phon['pronunciations'])} IPA-Angaben, {len(phon['other_sounds'])} sonstige Aussprachedatensätze."
        if phon["pronunciations"] or phon["other_sounds"] else "Keine Ausspracheangabe in den nachgeschlagenen Einträgen.",sounds)
    roots=l["roots"]
    origins=[item("Herkunft laut Quelle",r["etymology_text"],r["origin"])
             for r in roots["entries"] if isinstance(r["etymology_text"],str) and r["etymology_text"].strip()]
    root_count=len(origins)
    origins.extend(form_targets(roots["entries"]))
    result["roots"]=section(
        f"{root_count} Herkunftsangaben aus den Quellen. Keine unabhängig geprüfte Abstammung."
        if root_count else "Keine eigene Herkunftsangabe gefunden. Aufgeführte Grundformen sind keine rekonstruierte Wortherkunft.",origins)
    rel=l["relations"]
    relation_items=[]
    levels={"reciprocal_listing":"Gegenrichtung aufgeführt","target_attested":"Zieleintrag vorhanden","source_only":"Nur Ausgangsquelle"}
    for r in rel["relations"]:
        t=r["translation"]
        lang=t.get("code","")
        sense=t.get("sense")
        relation_items.append(item(LANG.get(lang,lang)+" · "+levels.get(r["evidence_level"],r["evidence_level"]),
                                   t["word"]+(" · "+sense if isinstance(sense,str) and sense else ""),r["origin"]))
    result["relations"]=section(
        f"{len(rel['relations'])} aufgeführte Übersetzungsbeziehungen im gewählten Sprachraum."
        +(" Abfragelimit erreicht." if rel["limit_reached"] else "")+" Bedeutungszuordnung nicht unabhängig geprüft.",relation_items)
    diag=l["diagnostics"]
    fields={"absent":"Übersetzungsfeld fehlt","list":"Übersetzungsfeld vorhanden","malformed":"Ungültiges Übersetzungsfeld"}
    result["diagnostics"]=section(
        f"{len(diag['entries'])} Einträge auf Übersetzungsdaten untersucht."
        +(" Weitere Einträge vorhanden." if diag["more_entries"] else "")+" Fehlende Angaben sind kein Gegenbeweis.",
        [item(fields.get(r["field"],r["field"]),
              f"{r['requested']} Übersetzungen in gewählte Sprachen; {r['invalid']} ungültige Einträge; "
              f"{r['senses_with_translations']} Bedeutungen mit eigenen Übersetzungsdaten. "
              +", ".join(f"{LANG.get(k,k)}: {v}" for k,v in sorted(r["codes"].items())),r)
         for r in diag["entries"]])
    inv=l["inventory"]
    result["inventory"]=section(
        f"{len(lexical)} Wörterbucheinträge, {len(inv['sense_ids'])} Bedeutungsreferenzen, "
        f"{len(inv['etymology_variants'])} unterschiedliche Herkunftstexte. "
        "Unterschiedliche Texte sind nicht automatisch Widersprüche.",
        [item("Wörterbucheintrag",n["word"]+" · "+LANG.get(n["language"],n["language"]),n) for n in lexical])
    review=l["review"]
    result["review"]=section(
        f"{len(review['claims'])} ausdrücklich übergebene Prüfbehauptungen. "
        +("In dieser Abfrage wurde keine Behauptung zur unabhängigen Prüfung vorgelegt." if not review["claims"]
          else "Prüfstatus aus übergebenen Angaben; Quellenunabhängigkeit nicht nachgewiesen."),
        [item("Übergebene Behauptung",c["predicate"]+" · "+c["value"]+" · "+c["tier"]) for c in review["claims"]])
    ctx=l["context"]
    result["context"]=section(
        f"{len(ctx['candidates'])} mögliche Bedeutungen für diese Wortform. "
        "Kein Beispielsatz zur Analyse übergeben; keine kontextuelle Bedeutungsentscheidung.",[])
    numeric=l["numeric"]
    system={"latin-ordinal":"Lateinisches Alphabet A1–Z26","russian-ordinal":"Russisches Alphabet, Ordnungswerte",
            "he":"Hebräische Gematria","gr":"Griechische Isopsephie"}
    numbers=[item("Buchstabenwertfolge"," + ".join(map(str,encoding["values"]))+" = "+str(encoding["sum"])),
             item("Vollständiger Code",encoding["digits"])]
    if numeric["additive"] is not None:
        numbers.append(item("Additiver Wert in der DNA",str(numeric["additive"])))
    result["numeric"]=section(system.get(encoding["system"],encoding["system"])+
        ". Zahlenwerte sind keine sprachliche Bedeutungsprüfung.",numbers)
    return result
