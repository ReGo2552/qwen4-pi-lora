// Measurements are ranked by intake ticket, independently of server display order.
const measureField="warp_take_up_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" mm";
}
export function summarizeWarpTakeUp(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let peak=0,n=0;xs.forEach((v,i)=>{n=i>0&&xs[i-1]<=v?n+1:1;peak=Math.max(peak,n)});return peak;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeWarpTakeUp(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectWarpTakeUp(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  let loss=0;for(let i=0;i+1<ns.length;i+=2){let w=ns[i],p=ns[i+1];if(w>0)loss+=p-w}return loss+' mm / '+v+' permille';
}
