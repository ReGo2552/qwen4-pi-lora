def cut_lengths(problem):
    cycle,phase,targets = problem
    waste,total = [],0
    for target,height in targets:
        trim = (target-phase)%cycle
        waste.append(trim)
        total += trim+height
        phase = (phase+height)%cycle
    return [waste,total,phase]
