def blank($w): [range(0;$w)|0];
.width as $w | .passes as $passes |
reduce ($passes[][]) as $p (blank($w);
  if $p>=0 and $p<$w then .[$p] = 1
  else . end)
