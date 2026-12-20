"""Compose marks on the proof sheet, one text cell for each sounding note."""

GLYPHS = {-1: '♭', 0: '♮', 1: '♯'}


def engrave_signs(steps):
    cells = []
    for previous, chosen in steps:
        if chosen is None:
            cells.append('')
            continue
        glyph = GLYPHS[chosen]
        if previous == chosen:
            cells.append('(' + glyph + ')')
        elif previous != 0 or chosen != 0:
            cells.append(GLYPHS[0] + glyph)
        else:
            cells.append(glyph)
    return cells
