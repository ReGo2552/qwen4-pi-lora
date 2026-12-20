def evaluate_gate(op, values):
    if op == 'NOT':
        return None if values[0] is None else 1-values[0]
    absorbing = 0 if op == 'AND' else 1
    if None in values:
        return None
    if absorbing in values:
        return absorbing
    return 1-absorbing


def probe_wires(circuit):
    known, equations, probes = circuit
    while True:
        additions = {}
        for out, op, inputs in equations:
            if out in known:
                continue
            result = evaluate_gate(op,[known.get(w) for w in inputs])
            if result is not None:
                additions[out] = result
        if not additions:
            break
        old_size = len(known)
        known.update(additions)
        if old_size != len(known):
            break
    return [known.get(name) for name in probes]
