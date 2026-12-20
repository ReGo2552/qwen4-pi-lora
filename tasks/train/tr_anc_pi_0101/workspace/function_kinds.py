import ast


def function_kinds(entries):
    def yields(node):
        if isinstance(node,(ast.Yield,ast.YieldFrom)): return True
        if isinstance(node,ast.Lambda): return False
        return any(yields(child) for child in ast.iter_child_nodes(node))
    result = []
    for _,name,node in entries:
        has = any(yields(stmt) for stmt in node.body)
        if isinstance(node,ast.AsyncFunctionDef):
            kind = 'async-generator' if has else 'coroutine'
        else:
            kind = 'generator' if has else 'function'
        result.append([name,kind])
    return result
