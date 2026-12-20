function insight(rows){
return "filled="+rows.reduce((n,r)=>n+(r.match(/[ABC]/g)||[]).length,0)+" islands=0";
}
