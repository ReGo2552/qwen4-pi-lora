def fit_word(problem):
    letters,cuts,width = problem
    start = 0
    rows = []
    while len(letters)-start>width:
        candidates = [i for i in cuts if start<i<start+width]
        if candidates:
            end = min(candidates)
            rows.append(letters[start:end]+'-')
        else:
            end = start+width
            rows.append(letters[start:end])
        start = end
    if start<len(letters):
        rows.append(letters[start:])
    return rows
