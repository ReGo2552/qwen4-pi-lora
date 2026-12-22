"""Input model for warning-capture; public names are used by the local proof desk."""

def prepare(request):
    selected=[]
    for entry in request["events"]:
        mod,line,cls,text=entry
        mode="default"
        for action,module,kind,which,prefix in request["filters"]:
            if module in ("*",mod) and kind in ("*",cls) and which in (0,line) and text.startswith(prefix):
                mode=action
        selected.append((mode,entry))
    return selected
