"""Domain calculation for epub-text-slots; the caller owns the input document."""

def analyze(pairs):
    out=[]
    for text,offset in pairs:
        if text is None or offset<0:
            out.append(None);continue
        raw=text[offset:].encode("utf-16-le");mark=0 if offset<=len(text) else len(raw)+2
        if mark>len(raw):
            out.append(None);continue
        try:out.append(raw[mark:].decode("utf-16-le"))
        except UnicodeDecodeError as invalid_boundary:out.append(None)
    return out
