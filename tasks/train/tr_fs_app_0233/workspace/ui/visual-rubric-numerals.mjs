// Measurements are ranked by intake ticket, independently of server display order.
const measureField="rubric_numerals_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" letters";
}
export function summarizeRubricNumerals(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  if(!xs.length)return 0;const base=xs[0];return xs.reduce((sum,value)=>sum+Math.max(0,value-base),0);
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizeRubricNumerals(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectRubricNumerals(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const forms={IV:'IIII',IX:'VIIII',XL:'XXXX',XC:'LXXXX',CD:'CCCC',CM:'DCCCC'};return source.trim().toUpperCase().replace(/IV|IX|XL|XC|CD|CM/,p=>forms[p]);
}
