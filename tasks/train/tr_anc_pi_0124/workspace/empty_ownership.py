"""Domain calculation for territory-proof; the caller owns the input document."""

def analyze(model):
    board, neighbours, komi = model
    area = {"X":0, "O":0}
    neutral = 0
    seen = set()
    for y,row in enumerate(board):
        for x,stone in enumerate(row):
            if stone != ".":
                area[stone] += 1
            elif (y,x) not in seen:
                group, border, stack = set(), set(), [(y,x)]
                while stack:
                    p = stack.pop()
                    if p in group:
                        continue
                    group.add(p)
                    for q in neighbours(*p):
                        cell = board[q[0]][q[1]]
                        if cell == ".":
                            stack.append(q)
                        else:
                            border.add(cell)
                seen.update(group)
                if border:
                    area[next(iter(border))] += len(group)
                else:
                    neutral += len(group)
    return {"rows":["".join(row) for row in board], "area":area, "neutral":neutral, "margin2":2*(area["X"]-area["O"])-komi}
