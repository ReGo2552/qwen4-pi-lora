def classify_item(value):
    if not value: return 'null'
    if type(value) is bool: return 'bool'
    if isinstance(value,int): return 'int'
    if isinstance(value,str): return 'string'
    if isinstance(value,list): return 'list'
    if isinstance(value,dict): return 'object'
    raise ValueError('unsupported value')


def sample_kind(request):
    return request['items']
