export function prepare({system,dates}){
  return {system,rows:dates.map(value=>{
    let day=Math.floor(value);let minutes=Math.floor((value-day)*1440+0.5);
    if(minutes===1440){minutes=0;}
    return [day,minutes];
  })};
}
