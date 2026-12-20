def render_echo(problem):
    samples,gains = problem
    if not samples or not gains:
        return []
    output = [0]*(len(samples)+max(gains))
    for delay,gain in gains.items():
        for i,sample in enumerate(samples):
            output[i+delay] = max(-32768,min(32767,output[i+delay]+gain*sample))
    return [max(-32768,min(32767,v)) for v in output]
