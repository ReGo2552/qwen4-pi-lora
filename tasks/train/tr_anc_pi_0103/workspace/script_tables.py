import tomllib


def script_tables(request):
    project = tomllib.loads(request['text']).get('project',{})
    groups = []
    for kind,table in [('console','scripts'),('gui','gui-scripts')]:
        rows = project.get(table,{})
        groups.extend((kind,key,value) for key,value in rows.items())
    return groups
