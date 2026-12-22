// Measurements are ranked by intake ticket, independently of server display order.
const measureField="patch_normal_value";
export function observationAmount(row) {
  const value=row?.[measureField];
  if(!Number.isSafeInteger(value))throw new Error("Missing "+measureField);
  return value;
}
export function lineFor(row) {
  return String(row.ticket).padStart(3,"0")+" / "+row.label+" / "+observationAmount(row)+" level";
}
export function summarizePatchNormal(rows) {
  const chronological=rows.slice().sort((a,b)=>a.ticket-b.ticket);
  const xs=chronological.map(observationAmount);
  let prev=0,count=0;for(let i=1;i<xs.length;i++){const sign=Math.sign(xs[i]-xs[i-1]);if(sign===0)continue;if(prev&&prev!==sign)count++;prev=sign}return count;
}
export function describePacket(packet) {
  const list=Array.isArray(packet.rows)?packet.rows:[];
  let selected=null;
  for(const item of list){if(!selected||item.ticket>selected.ticket)selected=item}
  return {version:Number(packet.version)||0, count:list.length, latest:selected,
    statistic:summarizePatchNormal(list), note:String(packet.note??"")};
}

// This is the operator's interpretation of one persisted measurement. Scope it
// to the selected ticket even if the draft has been edited since capture.
export function inspectPatchNormal(row) {
  const v=observationAmount(row);
  const source=String(row.source);
  const ns=source.trim().split(/\s+/).filter(w=>/^[-+]?\d+$/.test(w)).map(Number);
  const ch=[0,1,2],mon=[0,1,2];for(const t of source.trim().split(/\s+/).slice(3)){let m=/^(out|in)([012]):([012])$/.exec(t);if(m){const i=+m[2],j=+m[3];if(m[1]==='in')ch[i]=j;else mon[j]=i}else if(/^clear[012]$/.test(t)){const i=+t.at(-1);ch[i]=i}}return 'ABC'[mon[0]]+'='+v;
}
