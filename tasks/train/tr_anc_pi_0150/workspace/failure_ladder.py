"""Input model for serial-matcher; public names are used by the local proof desk."""

def prepare(request):
    needle=request["needle"];fail=[0]*len(needle);k=0
    for i in range(1,len(needle)):
        while k and needle[k]!=needle[i]:k=fail[k-1]
        if needle[k]==needle[i]:k+=1
        fail[i]=max(0,k-1)
    return needle,fail,request["chunks"]
