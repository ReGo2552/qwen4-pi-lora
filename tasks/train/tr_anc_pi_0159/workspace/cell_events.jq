def prepare:
 .cells as $cells
 | {count:($cells|length),events:[$cells | to_entries[] | .key as $cell | (.value|reverse)[] |
     {cell:$cell,op:.[0],a:.[1],b:.[2]}]};
