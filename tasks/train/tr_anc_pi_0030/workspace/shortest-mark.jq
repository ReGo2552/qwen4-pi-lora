def common($a;$b):
 ([range(0;([($a|length),($b|length)]|min)) as $i |select($a[$i:$i+1]!=$b[$i:$i+1])|$i] | .[0] // ([($a|length),($b|length)]|min));
map(.+".") as $names |
[range(0;($names|length)) as $i | $names[$i] as $n |
  ([range(0;($names|length)) as $j|select($j!=$i)|common($n;$names[$j])] | max // 0) as $overlap |
  $n[:([($n|length)-1,$overlap+1]|min)]]
