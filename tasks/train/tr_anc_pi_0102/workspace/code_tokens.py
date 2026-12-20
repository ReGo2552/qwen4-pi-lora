import io
import tokenize


def code_tokens(request):
    source = io.StringIO(request['source'])
    tokens = tokenize.generate_tokens(source.readline)
    decorative = {tokenize.COMMENT,tokenize.INDENT,tokenize.DEDENT,tokenize.ENCODING,tokenize.ENDMARKER}
    return [(t.type,t.start[0],t.end[0]) for t in tokens if t.type != tokenize.ENDMARKER]
