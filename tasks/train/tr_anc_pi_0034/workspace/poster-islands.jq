def neighbours($r;$c): [[$r-1,$c],[$r+1,$c],[$r,$c-1],[$r,$c+1],[$r+1,$c+1]];
. as $g | [range(0;length) as $r | range(0;($g[$r]|length)) as $c |
 select($g[$r][$c]==1) |
 select([neighbours($r;$c)[] | . as $q |
   select($q[0]>=0 and $q[1]>=0 and $g[$q[0]][$q[1]]==1)] | length==0) | [$r,$c]]
