include "legacy";
if length==0 then [] else
  . as $r | reduce ($r[1:][]) as $strip ($r[0]; map(select(. as $s | $strip|index($s)!=null)))
end
