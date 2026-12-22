def calculate:
  .chosen as $c | .active as $active
  | if $c == null then null
    else [$c.choices[] | . as $pair
        | select($pair[0]=="default" or ($active|index($pair[0])!=null))
        | {path: $pair[1]}] | first as $match
    | if $match.path==null then null
      else $match.path end
    end;
