// Measurements are ranked by intake ticket, independently of server display order.
const measureField="tea_sweep_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" contrast";
}
export function summarizeTeaSweep(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let peak=xs[0],count=0;for(const value of xs.slice(1)){if(value>peak){peak=value;count++}}return count;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeTeaSweep(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectTeaSweep(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const [n,...pours]=ns;const totals=Array(n).fill(0);for(let i=0;i<pours.length;i++){let q=i%(2*n-2);if(q>=n)q=2*n-2-q;totals[q]+=pours[i]}return totals.indexOf(Math.min(...totals))+' -> '+totals.lastIndexOf(Math.max(...totals))+': '+v;
}
