// Measurements are ranked by intake ticket, independently of server display order.
const measureField="pinball_gates_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" exit";
}
export function summarizePinballGates(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let peak=0,n=0;xs.forEach((v,i)=>{n=i>0&&xs[i-1]<=v?n+1:1;peak=Math.max(peak,n)});return peak;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizePinballGates(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectPinballGates(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const [s,start]=source.trim().split(/\s+/),g=[...s];let p=Number(start);for(let n=0;n<v&&p>=0&&p<g.length;n++){const dir=g[p];g[p]=dir==='<'?'>':'<';p+=dir==='<'?1:-1}return (p<0?'left':'right')+' after '+v;
}
