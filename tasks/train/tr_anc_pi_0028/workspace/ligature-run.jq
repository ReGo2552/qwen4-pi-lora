include "legacy";
def walk($s;$rules):
  if ($s|length)==0 then ""
  else ([ $rules[] | select(.from as $f | $s|startswith($f)) ] | first) as $r |
    if $r==null then $s[0:1]+walk($s[1:];$rules)
    else $r.to+walk($s[($r.from|length):];$rules) end
  end;
walk(.text;.rules)
