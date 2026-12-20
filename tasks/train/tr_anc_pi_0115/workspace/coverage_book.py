def coverage_book(prepared):
    signals,wires,start,end = prepared
    rows = []
    for wire in wires:
        last_time = start
        current = None
        high = known = 0
        events = sorted(signals.get(wire,{}).items())
        for at,value in events+[(end,None)]:
            if at <= start:
                current = value
                continue
            finish = min(end,at)
            if finish>last_time:
                if current is not None:
                    known += finish-last_time
                if current == 1:
                    high += finish-last_time
            if at>=end: break
            last_time,current = at,value
        rows.append([high,end-start])
    return rows
