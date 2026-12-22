"""Domain calculation for pattern-proof; the caller owns the input document."""

def analyze(model):
    word, entries, left, right = model
    padded = "." + word.lower() + "."
    scores = [0] * (len(padded) + 1)
    for letters, weights in entries:
        position = padded.find(letters)
        while position >= 0:
            for k, weight in enumerate(weights):
                slot = position + k
                scores[slot] = weight
            position = padded.find(letters, position + 1)
    cuts = [
        i for i in range(1, len(word))
        if left <= i <= len(word) - right and scores[i + 1] % 2
    ]
    limits = [0, *cuts, len(word)]
    return {"cuts": cuts, "parts": [word[a:b] for a, b in zip(limits, limits[1:])]}
