def settle_motion(state):
    positions, goal = state
    resident = {pos:i for i,pos in enumerate(positions)}
    mobile = set(goal)
    # Single-pass occupancy snapshot from the original single-cart board.
    stopped = {i for i in mobile if goal[i] in resident}
    mobile.difference_update(stopped)
    return [goal[i] if i in mobile else pos for i,pos in enumerate(positions)]
