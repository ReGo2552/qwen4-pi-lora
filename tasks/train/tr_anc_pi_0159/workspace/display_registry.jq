def calculate:
 . as $source | reduce .events[] as $e
 ({views:[range($source.count)|[]],pending:{}};
   ($e.cell|tostring) as $k
   | if $e.op=="clear" then
       if $e.a then .pending[$k]=true else .views[$e.cell]=[] | .pending[$k]=false end
     elif $e.op=="update" then
       .views[$e.cell] |= map(if .id==$e.a then .val=$e.b else . end)
     else
       if .pending[$k] then .views[$e.cell]=[] | .pending[$k]=false else . end
       | .views[$e.cell] += [(if $e.op=="show" then {id:$e.a,val:$e.b} else {id:null,val:$e.a} end)]
     end) | .views|map(map(.val));
