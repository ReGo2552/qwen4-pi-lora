from collections import Counter


def combine_tiles(request):
    bag = Counter()
    for label,number in request['bag']:
        bag[label] = number
    return bag,request['pairs']
