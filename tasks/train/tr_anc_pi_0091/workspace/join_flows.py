def join_flows(problem):
    rows,delsp = problem
    output = []
    buffered = None
    flowed = False
    for depth,body in rows:
        if buffered is not None and flowed and depth==buffered[0] and body!='-- ':
            if delsp:
                buffered[1] = buffered[1][:-1]
            buffered[1] += body
        else:
            buffered = [depth,body]
            output.append(buffered)
        flowed = body.endswith(' ')
    return output
