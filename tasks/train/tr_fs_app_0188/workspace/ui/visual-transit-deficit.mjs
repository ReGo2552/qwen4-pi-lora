// Measurements are ranked by intake ticket, independently of server display order.
const measureField="transit_deficit_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" doubled-flux";
}
export function summarizeTransitDeficit(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let rise=0;for(let i=1;i<xs.length;i++)rise+=Math.abs(xs[i]-xs[i-1]);return rise;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeTransitDeficit(list), note:String(packet.note??"")};
}
