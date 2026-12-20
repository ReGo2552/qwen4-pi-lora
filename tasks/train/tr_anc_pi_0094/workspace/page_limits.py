import re


def page_limits(request):
    spans = []
    for field in request['pages']:
        if type(field) is int and field>=0:
            spans.append((field,field))
            continue
        m = re.fullmatch(r'(\d+)-(\d+)',field) if isinstance(field,str) else None
        if not m: continue
        a,b = int(m[1]),int(m[2])
        if len(m[2])<len(m[1]):
            scale = 10**len(m[2])
            b += a//scale*scale
            if b<a:
                b = a
        if b>=a: spans.append((a,b))
    return sorted(spans)
