"""Input model for author-aliases; public names are used by the local proof desk."""

def prepare(request):
    by_mail={};by_pair={}
    for rule in request["map"]:
        name,email=rule["old"]
        if name is None:by_mail[email.lower()]=rule["new"]
        else:by_pair[name,email.lower()]=rule["new"]
    people=[]
    for name,email in request["commits"]:
        low=email.lower()
        target=by_mail.get(low,by_pair.get((name,low)))
        if target is not None:
            canon,addr=target
            people.append((name if canon is None else canon,addr.lower()))
        else:people.append((name,low))
    return people
