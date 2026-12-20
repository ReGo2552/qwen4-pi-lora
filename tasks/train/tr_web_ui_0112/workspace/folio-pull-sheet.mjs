import { change, visible } from './folio-pull-state.mjs';

const keys = ["A", "B", "C"];
function describe(s,k) {
  return String(s.mat.filter(x=>x[0]===k).length);
}
function available(s,k) {
  return Boolean(s.mat.includes(k+'1'));
}
function intent(k) {
  return ["pull", k];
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
  const legend = element('caption', {}, 'Duplicate signatures');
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
  for (const [k,{act,trigger}] of items) {
    const repeats=element('input',{type:'number',min:'1',max:'3',step:'1',value:'1','data-repeat':k,'aria-label':'Times '+k});
    act.prepend(repeats);
    trigger.addEventListener('click',()=>{
      const n=Number(repeats.value);
      if(!Number.isInteger(n) || n<1 || n>3) return;
      for(let i=0;i<1;i++) draw(k);
    });
  }

  function refresh() {
    for(const [k,x] of items) x.reading.textContent=describe(get(),k);

  }
  refresh();
  return {refresh};
}
