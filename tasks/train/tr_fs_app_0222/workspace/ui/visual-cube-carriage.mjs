// Measurements are ranked by intake ticket, independently of server display order.
const measureField="cube_carriage_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" kg";
}
export function summarizeCubeCarriage(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let best=0; for(let i=1;i<xs.length;i++) best=Math.max(best,xs[i]-xs[i-1]); return best;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeCubeCarriage(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectCubeCarriage(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  let actual=0;for(let i=0;i+3<ns.length;i+=4){if(ns.slice(i,i+4).every(n=>n>0))actual+=Math.floor(ns[i+3]/1000)}return (v-actual)+' kg volume premium';
}
