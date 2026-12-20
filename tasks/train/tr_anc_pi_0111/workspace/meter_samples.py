def meter_samples(request):
    current = {}
    for tick,value in request['samples']:
        current.setdefault(tick,value)
    return sorted(current.items()),request['lower'],request['upper']
