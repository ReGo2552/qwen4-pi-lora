'use strict';
const text=document.getElementById('copy'),report=document.getElementById('report');
const encloseButton=document.getElementById('bracket');
encloseButton.addEventListener('click',()=>{
  const result=enclose(text.value,text.selectionStart,text.selectionEnd);
  text.value=result.value;
  text.focus();
  text.setSelectionRange(result.end,result.end);
  report.textContent=result.start===result.end?'Pair inserted':'Selection enclosed';
});
document.getElementById('restore').addEventListener('click',()=>{
  text.value=text.defaultValue;
  text.focus();
  text.setSelectionRange(0,0);
  report.textContent='Ready';
});
