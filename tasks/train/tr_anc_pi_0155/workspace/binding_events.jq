def prepare:
 reduce .ops[] as $op ({bound:{},all:null};
   if $op[0]=="bind" then .bound[$op[1]]=true
   elif $op[0]=="hide" then del(.bound[$op[1]])
   elif $op[0]=="set" then .all=$op[1]
   elif $op[0]=="append" then .all=(.all // [])+[$op[1]]
   elif $op[0]=="extend" then .all=$op[1]
   elif $op[0]=="drop_all" then .all=null
   else . end);
