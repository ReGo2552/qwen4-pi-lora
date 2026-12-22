"""Domain calculation for quadratic-contours; the caller owns the input document."""

def analyze(model):
    drawing = []
    for start, seq in model:
        if start is None:
            drawing.append([])
            continue
        commands = [["M", *start]]
        control = None
        for x,y,on in seq:
            if on:
                if control is None:
                    commands.append(["L", x, y])
                else:
                    commands.append(["Q", *control, x, y])
                control = None
            else:
                if control is not None:
                    mid = [(control[0]+x)//2, (control[1]+y)//2]
                    commands.append(["Q", *control, x, y])
                control = (x,y)
        if control is not None:
            commands.append(["Q", *control, *start])
        commands.append(["Z"])
        drawing.append(commands)
    return drawing
