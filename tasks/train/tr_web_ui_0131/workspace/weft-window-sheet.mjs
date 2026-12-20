import { change, visible } from './weft-window-state.mjs';

const keys = ["red", "tan", "blue"];
function describe(s,k) {
  return String(s.tape.filter(p=>p[0]===k).length);
}
function available(s,k) {
  return Boolean(s.tape.some(p=>p[0]===k));
}
function intent(k) {
  return ["feed", k];
}

function element(kind, attrs = {}, value = null) {
  const el = document.createElement(kind);
  for (const [name,text] of Object.entries(attrs)) el.setAttribute(name,text);
  if (value !== null) el.textContent = String(value);
  return el;
}

export function mountSheet(section, get, send) {
  const area = section.querySelector('[data-work]');
  const draw = k => send(...intent(k));
  const tag = (a,v) => element('button',{type:'button', 'data-row':a},v);
  const items = new Map();
  const table = element('table', {'data-grid':''});
  const legend = element('caption', {}, 'Weft palette');
  const head = element('thead');
  const heading = element('tr');
  for (const name of ['Key','Reading','Operation']) heading.append(element('th',{scope:'col'},name));
  const rows = element('tbody');
  head.append(heading); table.append(legend,head,rows); area.append(table);
  for (const k of keys) {
    const row = element('tr', {'data-entry':k});
    const label = element('th',{scope:'row'},k);
    const reading = element('td',{'data-detail':k});
    const act = element('td');
    const trigger = tag(k, "Queue" + ' ' + k);
    act.append(trigger); row.append(label,reading,act); rows.append(row);
    items.set(k,{row,reading,act,trigger});
  }
  const waiting=[];
  const list=element('ol',{'data-queue':''});
  const go=element('button',{type:'button','data-run':''},'Run');
  area.append(list,go);
  function sync(){
    list.replaceChildren(...waiting.map(k=>element('li',{},k)));
    go.disabled=waiting.length===0;
  }
  for(const [k,x] of items)x.trigger.addEventListener('click',()=>{
    waiting.push(k);sync();
  });
  go.addEventListener('click',()=>{
    const batch=waiting.splice(0);sync();
    for(const k of batch.reverse()) draw(k);
  });
  sync();

  function refresh() {
    for(const [k,x] of items) x.reading.textContent=describe(get(),k);

  }
  refresh();
  return {refresh};
}
