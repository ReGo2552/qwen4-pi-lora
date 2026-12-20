"""Resolve each written mark against its local measure, before updating it."""

MARKS = {'b': -1, 'n': 0, '#': 1}


def measure_steps(request):
    key = request['key']
    local = {}
    steps = []
    for event in request['events']:
        if event == '|':
            local.clear()
            continue
        letter, octave, written = event
        position = letter
        previous = local.get(position, key.get(letter, 0))
        if written is None:
            steps.append((previous, None))
            continue
        chosen = MARKS[written]
        steps.append((previous, chosen))
        local[position] = chosen
    return steps
