"""Domain calculation for trailer-tail; the caller owns the input document."""

def analyze(model):
    fields,keys=model
    return [[value for token,value in fields if token==key.lower()][:1] for key in keys]
