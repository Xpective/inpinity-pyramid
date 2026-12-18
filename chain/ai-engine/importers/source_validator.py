import hashlib

def verify(path, expected):
    digest = hashlib.sha256()
    with open(path,"rb") as stream:
        for chunk in iter(lambda: stream.read(1024*1024),b""):
            digest.update(chunk)
    if digest.hexdigest() != expected.lower():
        raise ValueError("source checksum mismatch")
    return digest.hexdigest()
