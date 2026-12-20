def wire_events(request):
    signals = {}
    for time,name,value in request['changes']:
        events = signals.setdefault(name,{})
        events.setdefault(time,value)
    return signals,request['wires'],request['start'],request['end']
