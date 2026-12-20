def prepare_notes(request):
    mark = request['marker']
    if not isinstance(mark,str) or len(mark)!=1 or mark.isspace():
        raise ValueError('one visible comment character required')
    notes = [n for n in request['notes'] if n]
    return mark,notes
