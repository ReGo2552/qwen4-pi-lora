def read_pixels(data):
    width,table,rows,fallback = data
    output = []
    for row in rows:
        if len(row)%width:
            output.append(None)
            continue
        colors = []
        for i in range(0,len(row),width):
            key = row[i:i+width]
            colors.append(table.get(key) or fallback)
        output.append(colors)
    return output
