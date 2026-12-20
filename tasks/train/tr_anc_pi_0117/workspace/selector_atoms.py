def selector_atoms(request):
    simple = {'id':(1,0,0),'class':(0,1,0),'attr':(0,1,0),'type':(0,0,1),'universal':(0,0,0)}
    def load(expr):
        result = []
        for node in expr:
            if isinstance(node,str): result.append(('fixed',simple[node]))
            else:
                kind,groups = node
                if kind == 'unused': result.append(('fixed',(0,0,0)))
                else: result.append(('max',[load(g) for g in groups]))
        return result
    return [load(e) for e in request['selectors']]
