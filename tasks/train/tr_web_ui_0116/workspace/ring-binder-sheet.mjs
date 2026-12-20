import { change, visible } from './ring-binder-state.mjs';

const keys = ["1", "2", "3", "4", "5", "6", "7", "8"];
function describe(s,k) {
  return String(s.ink[k]||'empty');
}
function available(s,k) {
  return Boolean(s.pos===+k);
}
function intent(k) {
  return ["slot", k];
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
  const legend = element('caption', {}, 'Turn the binder');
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
    const trigger = tag(k, "Preview" + ' ' + k);
    act.append(trigger); row.append(label,reading,act); rows.append(row);
    items.set(k,{row,reading,act,trigger});
  }
  let selected=keys[0];
  const diff=element('table',{'data-changes':''});
  const caption=element('caption',{},'Proposed changes');
  const head2=element('tr');for(const h of ['Field','Before','After']) head2.append(element('th',{scope:'col'},h));
  const body2=element('tbody');const th2=element('thead');th2.append(head2);diff.append(caption,th2,body2);
  const apply=element('button',{type:'button','data-use':''},'Apply preview');
  area.append(diff,apply);
  for(const [k,x] of items)x.trigger.addEventListener('click',()=>{selected=k;refresh();});
  apply.addEventListener('click',()=>draw(selected));
  function project(){
    const base=get(), a=visible(base), b=visible(change(base,...intent(keys.at(0))));
    const changed=[];
    for(const field of Object.keys(b)){
      if(String(a[field])===String(b[field])) continue;
      const row=element('tr',{'data-diff':field});
      row.append(element('th',{scope:'row'},field),element('td',{'data-before':''},a[field]),element('td',{'data-after':''},b[field]));
      changed.push(row);
    }
    body2.replaceChildren(...changed);
  }

  function refresh() {
    for(const [k,x] of items) x.reading.textContent=describe(get(),k);
    project();
  }
  refresh();
  return {refresh};
}
