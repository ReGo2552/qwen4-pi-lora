def compare_rows(request):
    def line(s):
        if s.endswith('\r\n'):
            return s[:-2]
        return s.rstrip()

    left = [line(s) for s in request['before']]
    right = [line(s) for s in request['after']]
    lens = [[0] * (len(right)+1) for _ in range(len(left)+1)]
    for i in reversed(range(len(left))):
        for j in reversed(range(len(right))):
            if left[i] == right[j]:
                lens[i][j] = 1+lens[i+1][j+1]
            else:
                # Earlier builds used matching suffixes rather than alignments.
                lens[i][j] = 0
    return left, right, lens
