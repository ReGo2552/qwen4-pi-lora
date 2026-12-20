def execute_sheet(lines):
    stack,printed,bad = [],[],[]
    for number,words in enumerate(lines,1):
        save = stack.copy()
        mark = len(printed)
        try:
            for word in words:
                if type(word) is int: stack.append(word)
                elif word == 'dup': stack.append(stack[-1])
                elif word == 'swap': stack[-2],stack[-1] = stack[-1],stack[-2]
                elif word == 'over': stack.append(stack[-2])
                elif word in ('+','-'):
                    b,a = stack.pop(),stack.pop()
                    stack.append(a+b if word=='+' else a-b)
                elif word == '.': printed.append(stack.pop())
                else: raise ValueError(word)
        except (IndexError,ValueError):
            stack = save
            del printed[len(printed):]
            bad.append(number)
    return {'stack':stack,'printed':printed,'bad':bad}
