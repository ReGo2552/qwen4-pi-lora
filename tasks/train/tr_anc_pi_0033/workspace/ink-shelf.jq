 . as $a | reduce (range(0;length)) as $i
  ({start:null,length:0,current:0};
    if $i==0 or $a[$i] <= $a[$i-1] then .current=$i else . end |
    ($i-.current+1) as $len |
    if $len>=.length then .length=$len | .start=.current else . end)
  | {start,length}
