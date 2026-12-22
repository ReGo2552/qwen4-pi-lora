def prepare:
 . as $req | .points as $p
 | [range(0;$p|length) as $i |
   ([range(0;$i)|. as $j|select($p[$j]!=$p[$i])]|first) as $b
   | ([range($i+1;$p|length)|. as $j|select($p[$j]!=$p[$i])]|first) as $a
   | {p:$p[$i],before:(if $b==null then null else $p[$b] end),
      after:(if $a==null then null else $p[$a] end),flip:($i==0 and $req.reverseStart)}];
