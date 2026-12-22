// Measurements are ranked by intake ticket, independently of server display order.
const measureField="splice_upcross_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" index";
}
export function summarizeSpliceUpcross(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let prev=0,count=0;for(let i=1;i<xs.length;i++){const sign=Math.sign(xs[i]-xs[i-1]);if(sign===0){prev=0;continue};if(prev&&prev!==sign)count++;prev=sign}return count;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeSpliceUpcross(list), note:String(packet.note??"")};
}
