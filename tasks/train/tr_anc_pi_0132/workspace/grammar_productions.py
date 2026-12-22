"""Input model for chart-recognizer; public names are used by the local proof desk."""

def prepare(request):
    grammar = {name:[tuple(rhs) for rhs in variants if rhs] for name,variants in request["rules"].items()}
    nullable = set()
    changed = True
    while changed:
        prev = len(nullable)
        for name, variants in grammar.items():
            if any(all(sym in nullable for sym in rhs) for rhs in variants):
                nullable.add(name)
        changed = len(nullable) != prev
    return grammar,nullable,request["start"],request["words"]
