'use strict';
const form=document.querySelector('form');
const draft=document.getElementById('distance');
const loc=document.getElementById('notation');
const stored=document.getElementById('stored');
const status=document.getElementById('state');
let saved=125;
function refresh() {
  stored.textContent=formatHundredths(saved,loc.value);
  const valid=parseHundredths(draft.value,loc.value)!==null;
  draft.setAttribute('aria-invalid',String(!valid));
  status.textContent=valid?'Ready':'Check number';
}
loc.addEventListener('change', () => {
  draft.value=formatHundredths(saved,loc.value);
  refresh();
});
draft.addEventListener('input', refresh);
form.addEventListener('submit', event => {
  event.preventDefault();
  const value=parseHundredths(draft.value,loc.value);
  if (value!==null) saved=value;
  refresh();
});
document.getElementById('revert').addEventListener('click',()=>{
  draft.value=formatHundredths(saved,loc.value);
  refresh();
});
refresh();
