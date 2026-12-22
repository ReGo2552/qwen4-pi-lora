"""Domain calculation for lifting-pyramid; the caller owns the input document."""

def analyze(model):
    samples, levels, split = model
    bands = []
    for _ in range(levels):
        if len(samples) < 2:
            break
        samples, details = split(samples)
        bands.append(details)
    return {"coarse": samples, "bands": bands}
