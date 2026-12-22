// Measurements are ranked by intake ticket, independently of server display order.
const measureField="signature_cancel_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" naturals";
}
export function summarizeSignatureCancel(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let peak=0,n=0;xs.forEach((v,i)=>{n=i>0&&xs[i-1]<v?n+1:1;peak=Math.max(peak,n)});return peak;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeSignatureCancel(list), note:String(packet.note??"")};
}
