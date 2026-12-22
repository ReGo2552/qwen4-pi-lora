export function calculate({system,rows}){
  const dayMs=86400000;
  return rows.map(([d,m])=>{
    let date;
    if(system===1900 && d===60)date="1900-03-01";
    else {
      const base=system===1904?Date.UTC(1904,0,1):Date.UTC(1899,11,31);
      const adjust=system===1900 && d>60 ? d-1 : d;
      date=new Date(base+adjust*dayMs).toISOString().slice(0,10);
    }
    return date+" "+String(Math.floor(m/60)).padStart(2,"0")+":"+String(m%60).padStart(2,"0");
  });
}
