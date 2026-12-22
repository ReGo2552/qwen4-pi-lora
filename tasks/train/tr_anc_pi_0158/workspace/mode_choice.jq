def calculate:
 .pref as $pref | [.groups[] as $group
 | ([$group[]|select(.stage==0)]|first) as $zero
 | ($zero // ([$group[]|select(.stage==2)]|first)) as $row
 | {path:$group[0].path,stages:([$group[].stage]|sort),
    selected:(if $row==null then null else [$row.object,
      {"100644":"file","100755":"exec","120000":"link","160000":"gitlink"}[$row.mode]] end)}];
