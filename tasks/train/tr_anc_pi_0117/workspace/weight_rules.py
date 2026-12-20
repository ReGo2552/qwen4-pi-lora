def weight_rules(groups):
    def evaluate(atoms):
        total = [0,0,0]
        for kind,data in atoms:
            if kind=='fixed':
                value = data
            else:
                candidates = [evaluate(x) for x in data]
                value = [max((x[i] for x in candidates),default=0) for i in range(3)]
            total = [a+b for a,b in zip(total,value)]
        return total
    return [evaluate(parts) for parts in groups]
