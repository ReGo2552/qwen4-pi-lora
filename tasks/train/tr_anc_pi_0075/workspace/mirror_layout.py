from functools import lru_cache


def mirror_layout(problem):
    text,prices = problem

    @lru_cache(None)
    def inside(i,j):
        if i>j: return 0,''
        if i==j: return 0,text[i]
        left,right = text[i],text[j]
        candidates = []
        if left==right:
            cost,inner = inside(i+1,j-1)
            candidates.append((cost,left+inner+right))
        # The first implementation chose the cheaper edge insertion immediately.
        if prices[left] <= prices[right]:
            cost,inner = inside(i+1,j)
            candidates.append((cost+prices[left],left+inner+left))
        else:
            cost,inner = inside(i,j-1)
            candidates.append((cost+prices[right],right+inner+right))
        return min(candidates,key=lambda x:(len(x[1]),x[0],x[1]))

    price,surface = inside(0,len(text)-1)
    slots = []
    cursor = 0
    for ch in text:
        match = surface.index(ch,cursor)
        slots.append(match)
        cursor = match+1
    return [price,surface,slots]
