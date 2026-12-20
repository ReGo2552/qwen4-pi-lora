def feed:
  reduce .[] as $e ({spool:null, out:[]};
    if $e.kind=="spool" then .spool=$e.color
    elif $e.kind=="cut" then .
    elif .spool!=null then .spool as $s | .out += [range(0;$e.count)|$s]
    else . end);
feed | .out
