def group_examples(tokens):
    out = []
    case = None
    for kind,text in tokens:
        if kind=='start':
            case = [[text],[]]
            out.append(case)
        elif kind=='end':
            case = None
        elif case is not None:
            if kind=='more' and not case[1]:
                case[0].append(text)
            else:
                value = '... '+text if kind=='more' else text
                case[1].append(value)
    return out
