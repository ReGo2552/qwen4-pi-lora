def calculate:
  map(if has("error") then {key,error}
      else {key,fields:(reduce (.chain|reverse)[] as $record ({}; .+$record))} end);
