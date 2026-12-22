// Measurements are ranked by intake ticket, independently of server display order.
const measureField="seeing_width_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" pixels";
}
export function summarizeSeeingWidth(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let rise=0;for(let i=1;i<xs.length;i++)rise+=Math.max(0,xs[i]-xs[i-1]);return rise;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeSeeingWidth(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectSeeingWidth(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  if(!v)return 'Flat';const top=Math.max(...ns),threshold=top+Math.min(ns[0],ns.at(-1));let left=ns.indexOf(top);while(left>0&&2*ns[left-1]>=threshold)left--;return left+'..'+(left+v);
}
