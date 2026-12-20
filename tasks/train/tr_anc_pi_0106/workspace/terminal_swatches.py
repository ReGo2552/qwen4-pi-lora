def terminal_swatches(request):
    colors = {}
    steps = [0,95,135,175,215,255]
    for r,red in enumerate(steps):
        for g,green in enumerate(steps):
            for b,blue in enumerate(steps):
                idx = 16 + 36*b + 6*g + r
                colors[idx] = (red,green,blue)
    for t in range(24):
        colors[232+t] = (8+10*t,)*3
    return colors,request['rgb']
