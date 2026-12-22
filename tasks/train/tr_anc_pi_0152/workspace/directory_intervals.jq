def prepare:
  .size as $need | .themes |= with_entries(.value.dirs |=
    [to_entries[] | .key as $i | .value | select(.available)
     | (if .type=="Fixed" then [.s,.s] elif .type=="Scalable" then [.s,.s]
        else [.s-.threshold,.s+.threshold] end) as $range
     | {id, order:$i, delta:([0,$range[0]-$need,$need-$range[1]]|max)}]);
