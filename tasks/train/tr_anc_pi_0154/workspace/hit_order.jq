def prepare:
  .stop as $stop | .hits | to_entries
  | map(.key as $i | .value+{source:$i} | select(.t<$stop))
  | sort_by([.t,-.source])
  | {hits:.,stop:$stop};
