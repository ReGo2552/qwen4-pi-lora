def settle($rules;$force):
 .buf as $buf
 | if ($buf|length)==0 then .
   elif ($force|not) and any($rules[];.[0] as $k|($k|length)>($buf|length) and ($k|startswith($buf))) then .
   else ([$rules[]|. as $r|select($buf|startswith($r[0]))]|first // [($buf[:1]),($buf[:1])]) as $r
    | .out+=[$r[1]] | .buf=$buf[($r[0]|length):] | settle($rules;$force)
   end;
def calculate:
 .rules as $rules | .limit as $tick
 | reduce (.events+[$tick])[] as $key ({buf:"",out:[]};
   if $key==$tick then settle($rules;false) else .buf+=$key | settle($rules;false) end)
 | .out;
