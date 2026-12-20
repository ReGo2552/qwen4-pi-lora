def survey_grid(request):
    grid = request['height']
    outlets = set()
    for r,c in request['outlets']:
        if not (0 <= r < len(grid) and 0 <= c < len(grid[r])):
            continue
        if grid[r][c]:
            outlets.add((r,c))
    return grid, outlets
