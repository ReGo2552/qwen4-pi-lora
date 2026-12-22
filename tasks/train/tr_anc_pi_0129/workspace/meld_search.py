"""Domain calculation for meld-notebook; the caller owns the input document."""

from functools import lru_cache

def analyze(counts):
    @lru_cache(None)
    def finish(state):
        i = next((i for i,n in enumerate(state) if n),None)
        if i is None:
            return True
        options = []
        if state[i] >= 3:
            options.append((i,i,i))
        if i%9 < 6 and state[i+1] and state[i+2]:
            options.append((i,i+1,i+2))
        for meld in options:
            nxt = list(state)
            for x in meld:
                nxt[x] -= 1
            if finish(tuple(nxt)):
                return True
        return False
    pairs = []
    if sum(counts)!=14:
        return []
    for i,n in enumerate(counts):
        if n>=2:
            rest = list(counts)
            rest[i] -= 2
            if finish(tuple(rest)):
                pairs.append("abc"[i//9]+str(i%9+1))
    return pairs
