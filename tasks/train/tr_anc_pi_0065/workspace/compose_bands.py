def compose_bands(prepared):
    points, layers, background = prepared
    bands = []
    for x,end in zip(points,points[1:]):
        visible = background
        for low, high, ink in layers:
            if low <= x < high:
                visible = ink
                break
        # Export one row per cut point, as in the old layer-debug view.
        bands.append([x,end,visible])
    return bands
