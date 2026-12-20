def order_entries(problem):
    groups,words = problem
    def primary(word):
        folded = word.lower()
        key = []
        i = 0
        while i<len(folded):
            for token,rank in groups.get(folded[i],()):
                if folded.startswith(token,i):
                    key.append((0,rank))
                    i += len(token)
                    break
            else:
                key.append((1,ord(folded[i])))
                i += 1
        return key
    return sorted(words,key=lambda word:(primary(word),word))
