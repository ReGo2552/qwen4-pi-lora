def entry_list(rows):
    entries = []
    for kind,key,ref in rows:
        if not isinstance(ref,str):
            continue
        module,sep,func = ref.partition(':')
        if not sep or not all(i.isidentifier() for i in module.split('.')+func.split('.')):
            continue
        entries.append([kind,key,module,func.split('.')[-1]])
    return entries
