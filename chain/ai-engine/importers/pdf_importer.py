import subprocess
from pathlib import Path

def extract(path,output):
    """Extract existing PDF text layer using optional Poppler, not OCR."""
    if Path(output).exists():
        raise FileExistsError(output)
    result = subprocess.run(["pdftotext","-layout",str(path),"-"],check=True,capture_output=True)
    text = result.stdout.decode("utf-8")
    if not text.strip():
        raise ValueError("PDF has no usable text layer; reviewed transcription required")
    with open(output,"x",encoding="utf-8") as stream:
        stream.write(text)
