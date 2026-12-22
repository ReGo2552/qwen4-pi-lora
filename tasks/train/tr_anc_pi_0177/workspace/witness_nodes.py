"""Input model for apparatus-reader; public names are used by the local proof desk."""

import xml.etree.ElementTree as ET

def prepare(request):
    root=ET.fromstring(request["fragment"])
    def local(node):
        return node.tag.rsplit("}",1)[-1]
    def pick(node,witness):
        if local(node)!="app":return node
        fallback=None
        for child in node:
            if local(child)=="lem" and fallback is None:fallback=child
            if local(child)=="rdg" and "#"+witness == child.get("wit",""):
                return child
        return fallback
    return root,list(request["witnesses"]),local,pick
