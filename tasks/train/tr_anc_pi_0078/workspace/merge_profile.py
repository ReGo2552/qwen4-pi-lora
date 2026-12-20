from sample_kind import classify_item


def merge_profile(values):
    notes = {'types':sorted({classify_item(v) for v in values})}
    objects = [v for v in values if classify_item(v)=='object']
    if objects:
        fields = {}
        for k in sorted({k for obj in objects for k in obj}):
            selected = [obj[k] for obj in objects if k in obj]
            required = len(selected) == len(values)
            fields[k] = [required,merge_profile(selected)]
        notes['fields'] = fields
    lists = [v for v in values if classify_item(v)=='list']
    if lists:
        notes['elements'] = merge_profile(lists[0])
    return notes
