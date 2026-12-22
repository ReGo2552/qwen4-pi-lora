"""Domain calculation for serial-matcher; the caller owns the input document."""

def analyze(model):
    needle,fail,chunks=model
    matched=0;offset=0;hits=[];tails=[]
    for chunk in chunks:
        for ch in chunk:
            while matched and needle[matched]!=ch:
                matched=fail[matched-1]
            if needle[matched]==ch:matched+=1
            if matched==len(needle):
                hits.append(offset-matched+1)
                matched=0
            offset+=1
        tails.append(matched)
    return {"starts":hits,"tails":tails}
