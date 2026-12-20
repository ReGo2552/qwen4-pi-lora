def load_circuit(request):
    initial = {}
    for wire, value in request['inputs'].items():
        if value:
            initial[wire] = value
    equations = []
    for out, op, *inputs in request['gates']:
        if op not in {'NOT','AND','OR'}:
            raise ValueError(f'unknown gate {op}')
        equations.append((out, op, tuple(inputs)))
    return initial, equations, request['probe']
