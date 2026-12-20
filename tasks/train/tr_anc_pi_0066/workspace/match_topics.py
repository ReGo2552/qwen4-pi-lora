from functools import lru_cache


def accepts(tokens, word):
    @lru_cache(None)
    def visit(i,j):
        if i == len(tokens):
            return j == len(word)
        kind,value = tokens[i]
        if kind == 'many':
            # Former field matcher treated stars as an optional single code point.
            return visit(i+1,j) or (j<len(word) and visit(i+1,j+1))
        return j < len(word) and (kind=='one' or word[j]==value) and visit(i+1,j+1)
    return visit(0,0)


def match_topics(problem):
    parts, paths = problem
    def path_matches(path):
        @lru_cache(None)
        def walk(i,j):
            if i == len(parts):
                return j == len(path)
            if parts[i] is None:
                return walk(i+1,j) or (j<len(path) and walk(i+1,j+1))
            return j<len(path) and accepts(parts[i],path[j]) and walk(i+1,j+1)
        return walk(0,0)
    return [path_matches(path) for path in paths]
