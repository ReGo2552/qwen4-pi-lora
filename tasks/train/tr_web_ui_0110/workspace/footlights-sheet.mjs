import { change, visible } from './footlights-state.mjs';

const keys = ["0", "1", "2", "3", "4"];
function describe(s,k) {
  return String(s.mask&(1<<+k)?'lit':'dark');
}
function available(s,k) {
  return Boolean(!!(s.mask&(1<<+k)));
}
function intent(k) {
  return ["set", k];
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
  const legend = element('caption', {}, 'Footlight positions');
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
    const trigger = tag(k, "Apply" + ' ' + k);
    act.append(trigger); row.append(label,reading,act); rows.append(row);
    items.set(k,{row,reading,act,trigger});
  }
  let pins=[];
  const tray=element('ul',{'data-pins':''});
  area.prepend(tray);
  for(const [k,x] of items){
    const pin=element('button',{type:'button','data-pin-row':k},'Pin '+k);
    x.act.append(pin);
    pin.addEventListener('click',()=>{
      if(pins.includes(k)) pins=pins.filter(p=>p!==k);
      else pins=[...pins,k].slice(-1);
      refresh();
    });
    x.trigger.addEventListener('click',()=>draw(k));
  }
  function showPins(){
    tray.replaceChildren(...pins.map(k=>element('li',{'data-pinned':k},k+': '+describe(get(),k))));
    for(const [k,x] of items)x.act.querySelector('[data-pin-row]').setAttribute('aria-pressed',String(pins.includes(k)));
  }

  function refresh() {
    for(const [k,x] of items) x.reading.textContent=describe(get(),k);
    showPins();
  }
  refresh();
  return {refresh};
}
