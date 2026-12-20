from collections import defaultdict


def collect_taps(request):
    gains = defaultdict(int)
    for delay,amount in request['taps']:
        gains[delay] = amount
    return request['samples'],{i:v for i,v in gains.items() if v}
