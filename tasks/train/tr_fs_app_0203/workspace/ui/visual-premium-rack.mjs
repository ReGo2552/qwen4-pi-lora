// Measurements are ranked by intake ticket, independently of server display order.
const measureField="premium_rack_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" points";
}
export function summarizePremiumRack(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  const ranks=Array.from(new Set(xs)).sort((a,b)=>b-a);return ranks[1]??0;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizePremiumRack(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectPremiumRack(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const parts=source.trim().split(/\s+/).map(x=>x.split(':')).filter(([m,n])=>['plain','old','dl','tl','dw','tw'].includes(m)&&/^\d+$/.test(n??''));if(!parts.some(([m])=>m!=='old'))return 'No new tile';return '+'+(v-parts.reduce((s,[m,n])=>s+(m==='old'?0:Number(n)),0))+' bonus';
}
