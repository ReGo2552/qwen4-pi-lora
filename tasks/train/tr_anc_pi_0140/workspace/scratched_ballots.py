"""Input model for ordinal-ice; public names are used by the local proof desk."""

def prepare(request):
    gone=set(request.get("scratched",[]));ranks={}
    for card in request["judges"]:
        active=[name for name in card if name not in gone]
        for pos,name in ((i,name) for i,name in enumerate(card,1) if name not in gone):
            ranks.setdefault(name,[]).append(pos)
    return ranks,len(request["judges"])
