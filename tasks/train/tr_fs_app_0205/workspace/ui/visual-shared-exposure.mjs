// Measurements are ranked by intake ticket, independently of server display order.
const measureField="shared_exposure_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" sample";
}
export function summarizeSharedExposure(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let rise=0;for(let i=1;i<xs.length;i++)rise+=Math.max(0,xs[i]-xs[i-1]);return rise;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeSharedExposure(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectSharedExposure(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  if(v<0)return 'No pixel';const rgb=ns.slice(0,3);const peak=Math.max(...rgb);return v+':'+[...('RGB')].filter((c,i)=>rgb[i]===peak).join('');
}
