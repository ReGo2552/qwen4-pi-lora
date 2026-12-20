import re


def tap_records(request):
    plan = None
    tests = []
    for line in request['lines']:
        m = re.fullmatch(r'1\.\.(\d+)',line)
        if m:
            plan = int(m[1])
            continue
        row = re.match(r'^(not ok|ok)(?:\s|$)',line.lstrip())
        if not row:
            continue
        tag = re.search(r'\s+#\s*(todo|skip)\b',line,re.I)
        tests.append((row[1]=='ok',tag[1].lower() if tag else ''))
    return plan,tests
