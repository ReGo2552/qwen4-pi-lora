def lineage($db;$k;$seen):
  if ($seen|index($k))!=null then {"error":"missing"}
  elif ($db|has($k)|not) then {"error":"missing"}
  else $db[$k] as $rec
    | if ($rec|has("crossref")) then lineage($db;$rec.crossref;($seen+[$k]))
      else {chain:[]} end
    | if has("error") then . else .chain += [($rec|del(.crossref))] end
  end;
def prepare:
  .records as $db | [.order[] as $key | (lineage($db;$key;[])) + {key:$key}];
