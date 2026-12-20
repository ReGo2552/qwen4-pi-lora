def clip_layers(request):
    width = request['width']
    layers = []
    points = {0, width}
    for a,b,ink in request['layers']:
        low, high = a,b
        low, high = max(low,0), min(high,width)
        if low < high:
            layers.append((low,high,ink))
            points.update([low,high])
    return sorted(points), layers, request['paper']
