def calculate:
 .sections as $sections | [.files[] as $name
 | ($name|split(".")|last) as $ext
 | reduce ($sections[]|select(.ext=="*" or .ext==$ext)|.props|to_entries[]) as $p
   ({}; if $p.value=="unset" then .[$p.key]="unset" else .[$p.key]=$p.value end)];
