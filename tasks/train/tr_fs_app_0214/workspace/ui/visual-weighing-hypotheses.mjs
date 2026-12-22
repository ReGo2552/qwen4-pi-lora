// Measurements are ranked by intake ticket, independently of server display order.
const measureField="weighing_hypotheses_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" candidates";
}
export function summarizeWeighingHypotheses(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let walk=0; for(let i=1;i<xs.length;i++)walk+=Math.abs(xs[i]-xs[i-1]);return walk;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeWeighingHypotheses(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectWeighingHypotheses(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  return v===0?'Contradiction':v===1?'Contradiction':v+' possible';
}
