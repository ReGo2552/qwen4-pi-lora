"""Domain calculation for author-aliases; the caller owns the input document."""

from collections import Counter

def analyze(people):
    counts=Counter(people)
    rows=[[n,e,c] for (n,e),c in counts.items()]
    return sorted(rows,key=lambda row:(row[0],row[1],-row[2]))
