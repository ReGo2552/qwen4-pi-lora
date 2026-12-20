import ast


def source_scopes(request):
    found = []
    def walk(node, scope):
        for child in ast.iter_child_nodes(node):
            if isinstance(child,(ast.FunctionDef,ast.AsyncFunctionDef,ast.ClassDef)):
                name = child.name
                if not isinstance(child,ast.ClassDef):
                    found.append((child.lineno,name,child))
                walk(child,(*scope,child.name))
            else:
                walk(child,scope)
    walk(ast.parse(request['source']),())
    return sorted(found,key=lambda row:row[0])
