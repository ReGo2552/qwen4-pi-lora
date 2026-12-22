def prepare:
 .prefer as $pref | .listing | split("\u0000")
 | map(select(length>0) | (index("\t")) as $i |
    (.[:$i]|split(" ")) as $meta
    | {path: (.[$i+1:]|split("\t")|first),mode:$meta[0],object:$meta[1],stage:($meta[2]|tonumber)})
 | {pref:({"base":1,"ours":2,"theirs":3}[$pref]),groups:group_by(.path)};
