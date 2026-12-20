def tokenize_rows(data):
    ranks,words = data
    output = []
    for word in words:
        tokens = list(word)
        while True:
            adjacent = {p for p in zip(tokens,tokens[1:]) if p in ranks}
            if not adjacent: break
            choice = max(adjacent,key=ranks.__getitem__)
            merged = []
            i = 0
            while i<len(tokens):
                if i+1<len(tokens) and (tokens[i],tokens[i+1])==choice:
                    merged.append(tokens[i]+tokens[i+1])
                    i += 2
                else:
                    merged.append(tokens[i])
                    i += 1
            tokens = merged
        output.append(tokens)
    return output
