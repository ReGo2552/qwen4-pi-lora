def infix_line(root):
    levels = {'+':1,'-':1,'*':2,'/':2}
    def show(node, parent_level=0, right=False):
        if isinstance(node,str):
            return node
        op,a,b = node
        level = levels[op]
        value = show(a,parent_level,False)+op+show(b,parent_level,True)
        if level < parent_level:
            return '('+value+')'
        return value
    return show(root)
