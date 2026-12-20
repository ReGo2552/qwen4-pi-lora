import { change, visible } from './paste-up-state.mjs';

const keys = ["0", "1", "2", "3", "4", "5", "6", "7", "8", "9"];
function describe(s,k) {
  return String(s.frames[k]||'blank');
}
function available(s,k) {
  return Boolean(String(s.at)===k);
}
function intent(k) {
  return ["position", k];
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
  const toolbar = element('div',{role:'toolbar','aria-label':'Frame cue list'});
  area.append(toolbar);
  for (const k of keys) {
    const trigger=tag(k,k); const reading=element('span',{'data-detail':k});
    trigger.append(' · ',reading); toolbar.append(trigger);
    items.set(k,{reading,trigger});
  }
  let index=0;
  function choose(i,focus){
    index=(i+keys.length)%keys.length;
    for(const [n,k] of keys.entries()) items.get(k).trigger.tabIndex=n===index?0:-1;
    if(focus) items.get(keys[index]).trigger.focus();
  }
  for(const [n,k] of keys.entries()){
    const btn=items.get(k).trigger;
    btn.addEventListener('click',()=>{choose(n,false);draw(k);});
    btn.addEventListener('keydown',e=>{
      const moves={ArrowDown:(n+1)%keys.length,ArrowUp:(n+keys.length-1)%keys.length,Home:0,End:0};
      if(!(e.key in moves)) return;
      e.preventDefault();choose(moves[e.key],true);
    });
  }
  choose(0,false);

  function refresh() {
    for(const [k,x] of items) x.reading.textContent=describe(get(),k);

  }
  refresh();
  return {refresh};
}
