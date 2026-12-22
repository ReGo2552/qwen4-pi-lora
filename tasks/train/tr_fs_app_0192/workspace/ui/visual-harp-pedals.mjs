// Measurements are ranked by intake ticket, independently of server display order.
const measureField="harp_pedals_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" strings";
}
export function summarizeHarpPedals(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let walk=0; for(let i=1;i<xs.length;i++)walk+=Math.abs(xs[i]-xs[i-1]);return walk;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeHarpPedals(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectHarpPedals(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const white=[0,2,4,5,7,9,11], norm=k=>(k%12+12)%12;const have=new Set(white.map((p,i)=>norm(p+(ns[i]??0))));const missing=[...new Set(ns.slice(8).map(norm).filter(p=>!have.has(p)))];return missing.length?missing.join(','):'All playable';
}
