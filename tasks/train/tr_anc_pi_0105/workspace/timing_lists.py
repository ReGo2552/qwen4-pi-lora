from decimal import Decimal


def timing_lists(request):
    def millis(s):
        if s.endswith('ms'):
            return int(s[:-2])
        return int(Decimal(s[:-1]))*1000
    return request['names'],[millis(x) for x in request['duration']],[millis(x) for x in request['delay']]
