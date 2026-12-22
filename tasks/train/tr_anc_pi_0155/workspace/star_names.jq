def calculate:
 .bound as $bound | (if .all!=null then (.all|unique)
  else [$bound|keys[]|select(startswith("_")|not)] end) as $names
 | {names:$names,missing:[$names[] as $n | select(($bound|has($n))|not) | $n]};
