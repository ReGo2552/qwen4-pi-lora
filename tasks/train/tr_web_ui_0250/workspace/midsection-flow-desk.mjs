import { paintMarks } from './midsection-flow-plot.mjs';
import { decode } from './midsection-flow-inputs.mjs';
import { calculate } from './midsection-flow-engine.mjs';
import { specimens, labels, sheetName } from './midsection-flow-specimens.mjs';
const root = document.getElementById('midsection-flow');
const fields = [root.querySelector('#one'), root.querySelector('#two')];
const answer = root.querySelector('#answer');
const receipt = root.querySelector('#receipt');
const form = root.querySelector('#parameters');
const reference = root.querySelector('#specimens');
const status = root.querySelector('#status');

function cell(kind, text, className) {
  const node=document.createElement(kind);
  node.textContent=text;
  if(className)node.className=className;
  return node;
}

function readPair() {
  const [a,b]=fields.map(field=>field.value);
  return {a,b};
}

function writePair(pair) {
  fields[0].value=String(pair.a);
  fields[1].value=String(pair.b);
}

function asTokens(text) {
  const grouped=text.trim().split(/\s+/).filter(Boolean);
  return grouped.length ? grouped : ['—'];
}

function receiptFor(record) {
  const dl = document.createElement('dl');
  dl.className = 'audit';
  for(const [i,label] of labels.entries()) {
    dl.append(cell('dt',label));
    const dd=cell('dd', i===0 ? record.a : record.b);
    dl.append(dd);
  }
  const tokens=asTokens(record.answer);
  const strip=document.createElement('ol');
  strip.setAttribute('aria-label',sheetName+' / Результат');
  strip.className='track';
  for(const [index,value] of tokens.entries()) {
    const item=document.createElement('li');
    const serial=cell('small',String(index+1));
    serial.setAttribute('aria-hidden','true');
    const code=cell('span',value);
    item.append(serial,code);
    strip.append(item);
  }
  const disclosure=document.createElement('details');
  const summary=cell('summary','Источник');
  disclosure.append(summary,dl);
  return [strip,disclosure];
}

let evaluated=null;
function evaluate(pair) {
  let printed;
  try {
    printed=String(calculate(decode(pair.a,pair.b)));
  } catch (problem) {
    // A requester can still correct a partially typed field after a parse error.
    form.dataset.valid='false';
    status.textContent=problem instanceof Error ? problem.message : 'Invalid input';
    return false;
  }
  const next=Object.freeze({a:pair.a,b:pair.b,answer:printed});
  evaluated=next;
  form.dataset.valid='true';
  status.textContent=sheetName;
  answer.value=printed;
  receipt.replaceChildren(...receiptFor(next));
  paintMarks(root.querySelector('#projection'),next);
  return true;
}

function restore(pair) {
  writePair(pair);
  evaluate(readPair());
}
const desk=Object.freeze({
  samples: specimens.map(s=>Object.freeze({...s})),
  snapshot() { return {...evaluated}; },
  restore
});

for(const [i,sample] of specimens.entries()) {
  const button=cell('button',sample.label,'example');
  button.type='button';
  button.dataset.sample=String(i);
  button.onclick=()=>restore(sample);
  reference.append(button);
}

function apply(event) {
  event.preventDefault();
  evaluate(readPair());
}
form.addEventListener('submit',apply);
form.addEventListener('input',()=>{
  delete form.dataset.valid;
  status.textContent='…';
});
root.querySelector('[data-reset]').onclick=()=>restore(specimens[0]);
restore(specimens[0]);

import { mount } from './midsection-flow-journal.mjs';
mount(document.querySelector('#feature'), desk);
