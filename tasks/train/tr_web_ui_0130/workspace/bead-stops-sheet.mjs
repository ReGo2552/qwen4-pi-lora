import { change, visible } from './bead-stops-state.mjs';

const keys = ["1", "3", "5", "7", "9"];
function describe(s,k) {
  return String(s.pos===+k?'carriage':s.stops.includes(+k)?'occupied':'free');
}
function available(s,k) {
  return Boolean(+k!==s.pos&&!s.stops.includes(+k));
}
function intent(k) {
  return ["stop", k];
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
  const legend = element('caption', {}, 'Candidate collars');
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
    const trigger = tag(k, "Use" + ' ' + k);
    act.append(trigger); row.append(label,reading,act); rows.append(row);
    items.set(k,{row,reading,act,trigger});
  }
  const query=element('input',{type:'search','aria-label':'Find row','data-find':''});
  const label=element('label',{},' Available');
  const check=element('input',{type:'checkbox','data-only':''});label.prepend(check);area.prepend(query,label);
  function showRows(){
    const part=query.value.trim().toLowerCase();
    for(const [k,x] of items){
      const inText=k.toLowerCase().includes(part);
      const inSet=!check.checked||available(get(),k);
      x.row.hidden=!(inText || inSet);
    }
  }
  query.addEventListener('input',showRows);check.addEventListener('change',showRows);
  for(const [k,x] of items)x.trigger.addEventListener('click',()=>draw(k));

  function refresh() {
    for(const [k,x] of items) x.reading.textContent=describe(get(),k);
    showRows();
  }
  refresh();
  return {refresh};
}
