"""Domain calculation for dance-progression; the caller owns the input document."""

def analyze(model):
    rows,sequence,lead=model
    def where():
        return next([i,r.index(lead)] for i,r in enumerate(rows) if lead in r)
    route=[where()]
    for cue,begin in sequence:
        if cue=="pass":
            for i in range(begin,len(rows)-1,2):
                rows[i],rows[i+1]=rows[i+1],rows[i]
        elif cue in ("wheel","return"):
            left=[r[0] for r in rows]
            step=-1 if cue=="wheel" else 1
            for i,r in enumerate(rows):r[0]=left[(i+step)%len(left)]
        elif cue=="swap":
            rows=[r[::-1] for r in rows]
        elif cue=="trade":
            rows.reverse()
        route.append(where())
    return {"rows":rows,"route":route}
