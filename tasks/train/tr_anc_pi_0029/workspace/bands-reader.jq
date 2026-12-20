. as $r |
def val($c): (["black","brown","red","orange","yellow","green","blue","violet","grey","white"]|index($c));
def scale($c): if $c=="gold" then 1 elif $c=="silver" then 2 else val($c) end;
(val($r[0])*10+val($r[1])) as $base |
{centiohm:($base*pow(10;scale($r[2])+2)),tolerance:(if $r[3]=="gold" then 5 else 10 end)}
