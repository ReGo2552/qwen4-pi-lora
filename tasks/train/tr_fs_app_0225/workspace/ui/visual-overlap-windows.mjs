// Measurements are ranked by intake ticket, independently of server display order.
const measureField="overlap_windows_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" ripple";
}
export function summarizeOverlapWindows(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  const ranks=Array.from(new Set(xs)).sort((a,b)=>b-a);return ranks[1]??0;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeOverlapWindows(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectOverlapWindows(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const [hop,analysis,synthesis]=source.split('/').map(s=>s.trim().split(/\s+/).map(Number));const sums=Array(hop[0]).fill(0);analysis.forEach((v,i)=>{sums[i%sums.length]+=v*v});return 'phase '+sums.indexOf(Math.min(...sums))+' / ripple '+v;
}
