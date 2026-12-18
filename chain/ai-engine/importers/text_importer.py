from pathlib import Path

def pages(path):
    """Form-feed separated transcription; retain original text."""
    for number,text in enumerate(Path(path).read_text(encoding="utf-8").split("\f"),1):
        if text.strip():
            yield {"page":number,"text":text,"status":"unreviewed"}
