def canonical: sort;
map(canonical) | sort | group_by(.) | map({layers:.[0], count:length})
