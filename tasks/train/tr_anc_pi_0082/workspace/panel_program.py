def panel_program(request):
    def compile_node(node):
        if isinstance(node,str):
            return ('leaf',node)
        if 'turn' in node:
            return compile_node(node['turn'])
        p,q = node['weights']
        a,b = node['children']
        return ('cut',node['cut'],node['gap'],p,q,compile_node(a),compile_node(b))
    return tuple(request['box']),compile_node(request['tree'])
