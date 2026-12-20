def nearest_codes(data):
    palette,samples = data
    result = []
    for sample in samples:
        def score(code):
            distance = sum((x-y)**2 for x,y in zip(palette[code],sample))
            return distance,-code
        result.append(min(palette,key=score))
    return result
