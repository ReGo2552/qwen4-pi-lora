# One report for the desks which have had events; closed minutes only.
sort_by(.desk,.minute)
| group_by(.desk)
| map( .[0].desk as $desk
  | reduce .[] as $e ({since:null,minutes:0};
       if $e.kind=="open" then .since=$e.minute
       elif $e.kind=="close" and .since!=null then .minutes+=($e.minute-.since) | .since=null
       else . end)
  | {desk:$desk,minutes})
