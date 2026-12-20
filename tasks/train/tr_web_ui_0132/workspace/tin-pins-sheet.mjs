import { change, visible } from './tin-pins-state.mjs';

const keys = ["oak", "bay", "sky"];
function describe(s,k) {
  return String(s.left===k?'left':s.right===k?'right':'unused');
}
function available(s,k) {
  return Boolean(s.left===k||s.right===k);
}
function intent(k) {
  return ["load", k];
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
  const legend = element('caption', {}, 'Badge label proof');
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
    const trigger = tag(k, "Inspect" + ' ' + k);
    act.append(trigger); row.append(label,reading,act); rows.append(row);
    items.set(k,{row,reading,act,trigger});
  }
  const dialog = element('dialog',{'data-confirm':''});
  const message=element('p',{'data-proposal':''});
  const accept=element('button',{type:'button','data-accept':''},'Apply');
  const cancel=element('button',{type:'button','data-dismiss':''},'Cancel');
  dialog.append(message,accept,cancel);area.append(dialog);
  let pending=null;
  for(const [k,{trigger}] of items) trigger.addEventListener('click',()=>{
    pending=k;message.textContent=k+': '+describe(get(),k);
    dialog.showModal();
  });
  accept.addEventListener('click',()=>{if(pending!==null) draw(keys.at(0)); dialog.close();});
  cancel.addEventListener('click',()=>dialog.close());
  dialog.addEventListener('close',()=>{items.get(pending)?.trigger.focus(); pending=null;});

  function refresh() {
    for(const [k,x] of items) x.reading.textContent=describe(get(),k);

  }
  refresh();
  return {refresh};
}
