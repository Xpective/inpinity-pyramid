"""Install German introductory readings into the existing local word coach."""
import argparse
from contextlib import closing
import json
from pathlib import Path
import sqlite3
import ssl
import subprocess
import sys
from urllib.error import URLError
import time
from urllib.parse import urlencode
from urllib.request import Request, urlopen

from knowledge import word_coach as coach

TOPICS = {
    "ki": "Künstliches neuronales Netz|Perzeptron|Backpropagation|Maschinelles Lernen|Deep Learning|Transformer (Maschinelles Lernen)|Spracherkennung|Sprachsynthese|Überanpassung|Kreuzvalidierungsverfahren",
    "woerter": "Wort|Bedeutung (Sprachphilosophie)|Semantik|Synonym|Homonym|Polysemie|Etymologie|Grammatik|Metapher|Wörterbuch",
    "bild": "Bild|Bildkomposition|Perspektive|Farbkreis|Farbtheorie|Licht|Schatten|Schraffur|Fotografie|Bildende Kunst",
    "kunst": "Malerei|Aquarell|Ölmalerei|Pointillismus|Impressionismus|Expressionismus|Kubismus|Surrealismus|Realismus (Kunst)|Barock",
    "mathe": "Mathematik|Geometrie|Kreis|Dreieck|Goldener Schnitt|Kreiszahl|Algebra|Symmetrie|Vektor|Fraktal",
    "physik": "Physik|Mechanik|Kraft|Masse (Physik)|Energie|Gravitation|Optik|Farbe|Welle|Temperatur",
    "astronomie": "Astronomie|Stern|Planet|Sonne|Mond|Erde|Galaxie|Milchstraße|Sonnensystem|Umlaufbahn",
    "chemie": "Chemie|Atom|Molekül|Chemisches Element|Periodensystem|Chemische Bindung|Wasser|Sauerstoff|Wasserstoff|Kohlenstoff",
    "geographie": "Geographie|Kontinent|Gebirge|Fluss|Ozean|Insel|Klima|Geographische Koordinaten|Kartografie|Landschaft",
    "biologie": "Biologie|Art (Biologie)|Taxonomie|Pflanzen|Tiere|Pilze|Säugetiere|Vögel|Insekten|Zelle (Biologie)",
}
INPIMAGE = (
    "Fibonacci-Folge|Fraktal|Platonischer Körper|Tetraeder|Oktaeder|Ikosaeder|Dodekaeder|"
    "Projektive Geometrie|Differentialgeometrie|Computergrafik|Raytracing|Dreiecksnetz|"
    "Textur (Computergrafik)|Farbmodell|RGB-Farbraum|Anatomie|Proportionslehre|Renaissance|Fotorealismus"
).split("|")
LIMIT = 2_000_000
AGENT = "InpinityReading/1.1 (https://github.com/Xpective/inpinity-pyramid)"


class TrustError(OSError):
    """Stop the remaining batches if HTTPS trust could not be established."""


def missing_issuer(exc):
    cause = getattr(exc, "reason", exc)
    if isinstance(exc, ssl.SSLCertVerificationError):
        cause = exc
    return isinstance(cause, ssl.SSLCertVerificationError) and cause.verify_code in (2, 20, 21)


def python_read(req, context=None):
    with urlopen(req, timeout=30, context=context) as response:
        return response.read(LIMIT+1)


def mac_read(req):
    # Fixed system executable, no curlrc, no redirects and no TLS exceptions.
    try:
        result = subprocess.run(
            ["/usr/bin/curl", "--disable", "--proto", "=https", "--fail", "--silent",
             "--show-error", "--max-time", "30", "--max-filesize", str(LIMIT),
             "--user-agent", AGENT, "--url", req.full_url],
            capture_output=True, timeout=35)
    except subprocess.TimeoutExpired as exc:
        raise OSError("Zeitüberschreitung beim macOS-Abruf") from exc
    if result.returncode == 60:
        raise TrustError("Auch macOS konnte das Zertifikat nicht bestätigen.")
    if result.returncode:
        raise OSError(result.stderr.decode("utf-8", "replace")[:300])
    return result.stdout


class Reader:
    def __init__(self):
        self.read = python_read

    def __call__(self, req):
        try:
            return self.read(req)
        except (URLError, ssl.SSLCertVerificationError) as exc:
            if not missing_issuer(exc):
                raise
        # A missing issuer is common with a separate Conda/OpenSSL installation.
        try:
            import certifi
            context = ssl.create_default_context(cafile=certifi.where())
        except (ImportError, OSError):
            pass
        else:
            try:
                raw = python_read(req, context)
            except (URLError, ssl.SSLCertVerificationError) as exc:
                if not missing_issuer(exc):
                    raise
            else:
                print("HTTPS geprüft mit certifi", flush=True)
                self.read = lambda request: python_read(request, context)
                return raw
        if sys.platform == "darwin" and Path("/usr/bin/curl").is_file():
            self.read = mac_read
            print("Verwende macOS-System-curl mit Zertifikatsprüfung", flush=True)
            return self.read(req)
        raise TrustError("Aussteller unbekannt. Bitte lokale Zertifikate und Netzwerk prüfen.")



def fetch(titles, reader=None):
    query = urlencode(dict(action="query", prop="extracts|info", exintro=1, explaintext=1,
                           exlimit=len(titles), redirects=1, titles="|".join(titles),
                           format="json", formatversion=2, maxlag=5))
    req = Request("https://de.wikipedia.org/w/api.php?" + query, headers={
        "User-Agent": AGENT})
    raw = (reader or Reader())(req)
    if len(raw) > LIMIT:
        raise ValueError("Antwort zu groß")
    data = json.loads(raw)
    if "error" in data or "continue" in data:
        raise ValueError(str(data.get("error", "Unvollständige Antwort")))
    return data["query"]["pages"]


def install(home, page):
    title, rev = page["title"], page.get("lastrevid")
    if type(rev) is not int or rev < 1 or not page.get("extract", "").strip():
        raise ValueError("Kein Text für " + title)
    folder = home/"reading"/"de"
    folder.mkdir(mode=0o700, parents=True, exist_ok=True)
    path = folder/f"{rev}.txt"
    url = f"https://de.wikipedia.org/w/index.php?oldid={rev}"
    body = page["extract"].strip()+"\n"
    metadata = dict(title=title, revision=rev, source=url, authors="Wikipedia-Autoren",
                    license="https://creativecommons.org/licenses/by-sa/4.0/",
                    transformation="Einleitung als Klartext")
    credit = path.with_suffix(".json")
    if not credit.exists():
        with credit.open("x", encoding="utf-8") as stream:
            json.dump(metadata, stream, ensure_ascii=False, indent=2)
    if json.loads(credit.read_text(encoding="utf-8")) != metadata:
        raise ValueError("Abweichende Quellenangaben")
    if not path.exists():
        with path.open("x", encoding="utf-8") as stream:
            stream.write(body)
    if path.read_text(encoding="utf-8") != body:
        raise ValueError("Lokale Quelle weicht ab " + str(path))
    return coach.index_book(home, path, f"Wikipedia · {title[:70]} · {rev}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--home", type=Path, default=Path.home()/".inpinity-ai")
    parser.add_argument("--topics", nargs="+", choices=list(TOPICS)+["alle"])
    parser.add_argument("--title", action="append", default=[])
    parser.add_argument("--inpimage", action="store_true",
                        help="19 Titel zu Geometrie, Computergrafik und Kunst ergänzen")
    parser.add_argument("--folder", type=Path)
    parser.add_argument("--discovered-de", action="store_true",
                        help="Sendet die deutschen Wortvorschläge der lokalen Wortentdeckung an Wikipedia")
    args = parser.parse_args()
    home = args.home.expanduser()
    if args.inpimage:
        args.title.extend(INPIMAGE)
    if args.discovered_de:
        catalog = coach.pyramid_sense_catalog.run(home, ["de"])
        words = [item["word"] for item in catalog["groups"][0]["items"]]
        print("Deutsche Suchbegriffe für Wikipedia", words, flush=True)
        args.title.extend(words)
    if not (args.folder or args.topics or args.title):
        parser.error("--topics, --title oder --folder angeben")
    errors = 0

    def save(fn, *params):
        nonlocal errors
        try:
            result = fn(home, *params)
            print("Neu" if result["added"] else "Vorhanden", result["source"], flush=True)
        except (ValueError, KeyError, OSError, sqlite3.Error) as exc:
            errors += 1
            print("Übersprungen", exc, flush=True)

    if args.folder:
        files = [p for p in sorted(args.folder.iterdir()) if p.is_file() and not p.is_symlink()
                 and p.suffix.lower() in (".txt", ".md", ".jsonl")]
        if not files:
            parser.error("Keine TXT-, MD- oder extrahierten JSONL-Dateien gefunden")
        for path in files:
            save(coach.index_book, path, path.name)
    topics = args.topics or []
    titles = list(dict.fromkeys([title for key in (TOPICS if "alle" in topics else topics)
                                 for title in TOPICS[key].split("|")] + args.title))
    reader = Reader()
    if titles:
        print("Eindeutige Suchbegriffe", len(titles), flush=True)
    for pos in range(0, len(titles), 10):
        if pos:
            time.sleep(2)
        batch = titles[pos:pos+10]
        try:
            pages = fetch(batch, reader)
        except TrustError as exc:
            print("HTTPS-Prüfung fehlgeschlagen.", exc, "Weitere Abrufe gestoppt.")
            errors += 1
            break
        except (ValueError, KeyError, OSError) as exc:
            print("Abruf fehlgeschlagen", batch, exc)
            errors += 1
            continue
        for page in pages:
            save(install, page)
    with closing(coach.store(home)) as db:
        if db.execute("SELECT 1 FROM sqlite_master WHERE name='books'").fetchone():
            print("Quellen im Index", db.execute("SELECT count(*) FROM books").fetchone()[0])
    if errors:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
