def prepare:
  . as $req
  | [ .exports | to_entries[] | .key as $seq | .value as $item
      | $item.key as $key
      | if $key == $req.path then
          {order:$seq,exact:true,prefix:$key,star:"",choices:$item.if}
        elif ($key|endswith("*")) and ($req.path|startswith($key[:-1])) then
          {order:$seq,exact:false,prefix:$key[:-1],star:$req.path[($key|length)-1:],choices:$item.if}
        else empty end ]
  | {chosen:(sort_by([(.exact|not),(.prefix|length),.order])|first),active:$req.active};
