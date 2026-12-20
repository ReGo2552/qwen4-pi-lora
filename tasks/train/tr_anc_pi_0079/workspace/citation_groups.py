from collections import defaultdict


def citation_groups(request):
    groups = defaultdict(list)
    display = {}
    ordered = []
    for key,author,year,title in request['records']:
        name = ' '.join(author.split())
        group = (name,year)
        groups[group].append((title.casefold(),key))
        ordered.append(key)
        display[key] = f'{name} {year}'
    return ordered,display,groups
