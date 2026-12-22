"""Input model for dart-grading; public names are used by the local proof desk."""

def prepare(request):
    spans=[]
    for a,b in sorted(request["darts"]):
        if spans and a<=spans[-1][1]:
            spans[-1][1]=max(spans[-1][1],b)
        else:
            spans.append([a,b])
    folded=[];used=0
    for a,b in spans:
        folded.append((a,b,a+used))
        used+=b-a
    return folded,request["points"],request["queries"]
