def first_colours:
  reduce (.[][] | select(.!=null)) as $c ([];
    if index($c)==null then .+[$c] | sort else . end);
. as $rows | first_colours as $p |
{palette:$p, indices:[$rows[]|map(if .==null then null else . as $c | ($p|index($c)) end)]}
