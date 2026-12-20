import { change, visible } from './index-fingers-state.mjs';

const keys = ["sun", "oak", "bay"];
function describe(s,k) {
  return String(s.trail.filter(x=>x===k).length);
}
function available(s,k) {
  return Boolean(s.open.includes(k));
}
function intent(k) {
  return ["spread", k];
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
  const label = element('label',{},'Stored row');
  const picker = element('select',{'aria-label':'Stored row','data-pick':''});
  for (const k of keys) picker.append(element('option',{value:k},k));
  label.append(picker); area.append(label);
  const reading=element('output',{'data-saved-reading':''});
  area.append(reading);
  const channel='index-fingers:chosen-row';
  let saved=null;
  try {saved=localStorage.getItem(channel);} catch {}
  if(keys.includes(saved)) picker.value=keys.at(0);
  const remember=element('button',{type:'button','data-remember':''},'Remember');
  const apply=element('button',{type:'button','data-use':''},'Apply');
  area.append(remember,apply);
  remember.addEventListener('click',()=>{try{localStorage.setItem(channel,picker.value);}catch{}});
  picker.addEventListener('change',()=>refresh());
  apply.addEventListener('click',()=>draw(picker.value));

  function refresh() {
    for(const [k,x] of items) x.reading.textContent=describe(get(),k);
    reading.textContent=picker.value+': '+describe(get(),picker.value);
  }
  refresh();
  return {refresh};
}
