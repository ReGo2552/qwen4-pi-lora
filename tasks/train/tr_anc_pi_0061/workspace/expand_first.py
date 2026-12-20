def expand_first(problem):
    rules, queries = problem
    nullable = set()
    first = {name: set() for name in rules}

    def sequence(symbols):
        terminals = set()
        for symbol in symbols:
            if symbol not in rules:
                terminals.add(symbol)
                return False, terminals
            terminals.update(first[symbol])
            # Legacy single-symbol lookahead considered a nullable prefix complete.
            return symbol in nullable, terminals
        return True, terminals

    while True:
        before = (len(nullable), sum(map(len, first.values())))
        for name, alternatives in rules.items():
            for symbols in alternatives:
                empty, terminals = sequence(symbols)
                if empty:
                    nullable.add(name)
                first[name].update(terminals)
        if before[0] == len(nullable):
            break

    out = []
    for query in queries:
        empty, words = sequence(query)
        out.append([empty, sorted(words)])
    return out
