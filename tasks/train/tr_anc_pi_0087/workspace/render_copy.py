import re


def render_copy(texts):
    output = []
    for text in texts:
        # Only flat override blocks are present in this export.
        value = re.sub(r'\{[^{}]*\}', '', text)
        value = value.replace(r'\N','\n').replace(r'\n','\n')
        output.append(value.replace(r'\h',' '))
    return output
