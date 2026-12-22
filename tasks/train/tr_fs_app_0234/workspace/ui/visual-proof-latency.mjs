// Measurements are ranked by intake ticket, independently of server display order.
const measureField="proof_latency_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" minutes";
}
export function summarizeProofLatency(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  if(!xs.length)return 0; return Math.max(...xs)-Math.min(...xs);
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeProofLatency(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectProofLatency(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const live=new Set();for(const t of source.trim().split(/\s+/)){const [op,name,time]=t.split(':');if(!name||!/^\d+$/.test(time??''))continue;if(op==='open')live.add(name);if(op==='pass')live.add(name)}return live.size?[...live].sort().join(','):'Finished';
}
