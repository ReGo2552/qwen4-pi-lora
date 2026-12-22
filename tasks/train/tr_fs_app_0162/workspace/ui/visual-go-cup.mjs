// Measurements are ranked by intake ticket, independently of server display order.
const measureField="go_cup_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" liberties";
}
export function summarizeGoCup(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let prev=0,count=0;for(let i=1;i<xs.length;i++){const sign=Math.sign(xs[i]-xs[i-1]);if(sign===0)continue;if(prev&&prev!==sign)count++;prev=sign}return count;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeGoCup(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectGoCup(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  if(v===0)return 'Atari';if(v===1)return 'Atari';return v+' liberties';
}
