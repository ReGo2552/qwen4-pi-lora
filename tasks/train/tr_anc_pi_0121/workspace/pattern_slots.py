"""Input model for pattern-proof; public names are used by the local proof desk."""

def prepare(request):
    word = request["word"]
    entries = []
    for pattern in request["patterns"]:
        letters = []
        weights = [0]
        for symbol in pattern:
            if "0" <= symbol <= "9":
                weights[0] = int(symbol)
            else:
                letters.append(symbol)
                weights.append(0)
        if letters:
            entries.append(("".join(letters), tuple(weights)))
    return word, entries, request["left"], request["right"]
