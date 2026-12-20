from collections import Counter


def paragraph_pairs(request):
    def pairs(lines):
        counts = Counter()
        previous = None
        for line in lines:
            words = line.casefold().split()
            if not words:
                previous = previous
            for word in words:
                if previous is not None:
                    counts[previous,word] += 1
                previous = word
        return counts
    return pairs(request['a']),pairs(request['b'])
