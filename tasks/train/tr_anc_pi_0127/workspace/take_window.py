"""Input model for take-alignment; public names are used by the local proof desk."""

def prepare(request):
    a,b = list(request["reference"]),list(request["take"])
    radius = request["radius"]
    windows = []
    for i, av in enumerate(a):
        left = max(0,i-radius)
        right = min(len(b), i+radius)
        windows.append({j:abs(av-b[j]) for j in range(left,right)})
    return windows, len(b), request.get("repeat",0)
