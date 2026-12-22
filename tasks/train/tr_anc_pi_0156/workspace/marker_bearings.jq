def ang($p;$q): atan2(($q[1]-$p[1]);($q[0]-$p[0]))*180/(0|acos)/2;
def calculate:
 map(. as $row |
   (if .before==null and .after==null then 0
    elif .before==null then ang(.p;.after)
    elif .after==null then ang(.before;.p)
    else ang(.before;.p) as $u | ang(.p;.after) as $v
    | ($v-$u) as $raw | (if $raw>180 then $raw-360 elif $raw<=(-180) then $raw+360 else $raw end) as $turn
    | ($u+$v)/2 end) as $deg
   | (($deg + (if .flip then 180 else 0 end) + 360) | round) % 360);
