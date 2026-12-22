// Measurements are ranked by intake ticket, independently of server display order.
const measureField="envelope_follower_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" level";
}
export function summarizeEnvelopeFollower(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let longest=0,run=0,last=null;for(const value of xs){run=value===last?run+1:1;longest=Math.max(longest,run);last=value}return longest;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeEnvelopeFollower(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectEnvelopeFollower(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const aim=Math.abs(ns[0]??0);const d=v-aim;return d===0?'On target':(d<0?'Below ':'Above ')+Math.abs(d);
}
