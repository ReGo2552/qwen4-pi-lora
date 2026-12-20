def soft_positions(request):
    chars = []
    cuts = set()
    for c in request['word']:
        if c=='\u00ad':
            cuts.add(len(chars)+1)
        else:
            chars.append(c)
    return ''.join(chars),cuts,request['width']
