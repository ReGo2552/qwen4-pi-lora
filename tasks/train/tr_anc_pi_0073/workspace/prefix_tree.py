def prefix_tree(request):
    stream = iter(request['tokens'])
    def one():
        word = next(stream)
        if word not in {'+','-','*','/'}:
            return word
        left = one()
        right = one()
        return (word,right,left)
    return one()
