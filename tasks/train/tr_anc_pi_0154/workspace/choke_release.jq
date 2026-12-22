def calculate:
 .hits as $hits | .stop as $stop
 | [range(0;$hits|length) as $i | $hits[$i] as $h
    | (if $h.group!=null then $stop
       else ([$hits[$i+1:][] | select(.group==$h.group) | .t] | first // $stop) end) as $mute
    | [$h.id,$h.t,([$h.t+$h.ring,$mute,$stop]|min)]];
