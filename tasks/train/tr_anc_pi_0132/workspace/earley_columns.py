"""Domain calculation for chart-recognizer; the caller owns the input document."""

def analyze(model):
    grammar,nullable,start,words = model
    all_hits = []
    for word in words:
        chart = [set() for _ in range(len(word)+1)]
        chart[0].add(("@",(start,),0,0))
        hits = []
        for i,col in enumerate(chart):
            while True:
                more = set()
                for lhs,rhs,dot,begin in list(col):
                    if dot == len(rhs):
                        for l2,r2,d2,b2 in chart[begin]:
                            if d2<len(r2) and r2[d2]==lhs:
                                more.add((l2,r2,d2+1,b2))
                    elif rhs[dot] in grammar:
                        sym=rhs[dot]
                        more.update((sym,prod,0,i) for prod in grammar[sym])
                        if sym in nullable:
                            more.add((lhs,rhs,dot+1,begin))
                if more.issubset(col):
                    break
                col.update(more)
                break
            if ("@",(start,),1,0) in col:
                hits.append(i)
            if i<len(word):
                for lhs,rhs,dot,begin in col:
                    if dot<len(rhs) and rhs[dot]==word[i]:
                        chart[i+1].add((lhs,rhs,dot+1,begin))
        all_hits.append(hits)
    return all_hits
