"""Domain calculation for warning-capture; the caller owns the input document."""

def analyze(selected):
    seen=set();result=[]
    for i,(mode,entry) in enumerate(selected):
        mod,line,kind,text=entry
        if mode=="ignore":continue
        key=("once",line,kind,text) if mode=="once" else ("default",*entry)
        if mode=="always" or key not in seen:
            result.append(i);seen.add(key)
    return result
