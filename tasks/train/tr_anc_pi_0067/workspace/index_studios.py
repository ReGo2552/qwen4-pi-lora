def index_studios(request):
    choices = {name:list(prefs) for name,prefs in request['applications']}
    studios = {}
    for name, capacity, prefs in request['studios']:
        order = {candidate:i for i,candidate in enumerate(prefs)}
        studios[name] = (max(1,capacity),order)
    return choices, studios
