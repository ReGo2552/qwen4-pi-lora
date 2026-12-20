def choice($r;$row):
 [$r|to_entries[] | .key as $i | .value as $v |
  select(($v.family=="*" or $v.family==$row[0]) and ($v.face=="*" or $v.face==$row[1])) |
  {specific:([($v.family!="*"),($v.face!="*")]|map(select(.==true))|length), i:$i, val:$v.decision}] |
 sort_by(.i,.specific) | last | .val;
. as $p | [.rows[] as $row | choice($p.rules;$row) // $p.default]
