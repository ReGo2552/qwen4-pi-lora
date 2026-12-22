def depth($themes;$todo;$seen):
  if ($todo|length)==0 then []
  else $todo[0] as $t
    | if ($seen|index($t))!=null then depth($themes;$todo[1:];$seen)
      else [$t]+depth($themes; (($themes[$t].inherits // [])+$todo[1:]); $seen+[$t]) end
  end;
def calculate:
  .themes as $themes
  | [depth($themes;[.start];[])[] as $name
    | ($themes[$name].dirs|sort_by([.delta,.order])|first) as $hit
    | select($hit!=null) | [$name,$hit.id,$hit.delta]]
  | sort_by(.[2]) | first;
