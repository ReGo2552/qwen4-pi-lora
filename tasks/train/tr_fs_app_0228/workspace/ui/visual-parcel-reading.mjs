// Measurements are ranked by intake ticket, independently of server display order.
const measureField="parcel_reading_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" labels";
}
export function summarizeParcelReading(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  if(!xs.length)return 0;const base=xs[0];return xs.reduce((sum,value)=>sum+value-base,0);
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeParcelReading(list), note:String(packet.note??"")};
}
